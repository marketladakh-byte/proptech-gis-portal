'use client';

import React, { useEffect, useRef, useState } from 'react';
import {
  Crosshair,
  Layers,
  LocateFixed,
  Minus,
  Plus,
  Satellite,
  Map as MapIcon,
} from 'lucide-react';
import { getSpatialLayer } from '@/lib/api-client';
import { loadMapAdapter } from '@/lib/map-adapters/ProviderAdapters';
import type { IMapEngineAdapter } from '@/lib/map-adapters/types';
import { CHEONGJU_CENTER } from '@/lib/seed-data';
import { useMapStore } from '@/stores/useMapStore';
import { useUIStore } from '@/stores/useUIStore';
import type {
  ListingSummary,
  MapEngine,
  RegionCluster,
  SpatialLayerId,
} from '@/types/api';

interface MapCanvasProps {
  listings: ListingSummary[];
  clusters: RegionCluster[];
  onRadiusPick: (lat: number, lng: number) => void;
  onViewportMoved?: (bounds: {
    sw_lat: number;
    sw_lng: number;
    ne_lat: number;
    ne_lng: number;
    zoom: number;
  }) => void;
}

const ENGINE_OPTIONS: { id: MapEngine; label: string }[] = [
  { id: 'maplibre', label: 'MapLibre' },
  { id: 'naver', label: '네이버' },
  { id: 'kakao', label: '카카오' },
  { id: 'google', label: '구글' },
];

const LAYER_OPTIONS: { id: SpatialLayerId; label: string }[] = [
  { id: 'cadastral', label: '연속지적도' },
  { id: 'price_h3', label: '시세 히트맵' },
  { id: 'school_districts', label: '학군 구역' },
  { id: 'poi', label: '주요 POI' },
];

export function MapCanvas({
  listings,
  clusters,
  onRadiusPick,
  onViewportMoved,
}: MapCanvasProps) {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const adapterRef = useRef<IMapEngineAdapter | null>(null);
  const [adapterReadySeq, setAdapterReadySeq] = useState(0);
  const [layerPanelOpen, setLayerPanelOpen] = useState(false);

  const {
    lat,
    lng,
    zoom,
    engine,
    mapType,
    activeLayers,
    radiusFilter,
    radiusPickMode,
    hoveredListingId,
    selectedListingId,
    markerDensity,
    setEngine,
    setMapType,
    toggleLayer,
    setRadiusPickMode,
    setSelectedListingId,
    setViewport,
  } = useMapStore();

  const { areaUnit, leftDrawerOpen } = useUIStore();

  // Keep latest callbacks in refs so mount doesn't re-trigger unnecessarily
  const callbacksRef = useRef({
    onRadiusPick,
    onViewportMoved,
    setSelectedListingId,
    setViewport,
  });
  callbacksRef.current = {
    onRadiusPick,
    onViewportMoved,
    setSelectedListingId,
    setViewport,
  };

  // Mount or switch map engine while preserving { lat, lng, zoom, layers, selectedListingId }
  useEffect(() => {
    let cancelled = false;
    const container = containerRef.current;
    if (!container) return;

    const currentState = adapterRef.current?.getState() ?? { lat, lng, zoom };
    if (adapterRef.current) {
      adapterRef.current.unmount();
      adapterRef.current = null;
    }

    loadMapAdapter(engine).then(async (adapter) => {
      if (cancelled || !containerRef.current) return;
      adapterRef.current = adapter;
      await adapter.mount(containerRef.current, {
        lat: currentState.lat,
        lng: currentState.lng,
        zoom: currentState.zoom,
        mapType,
        onViewportChange: (vp) => {
          callbacksRef.current.setViewport(vp.lat, vp.lng, vp.zoom);
          callbacksRef.current.onViewportMoved?.({
            ...vp.bounds,
            zoom: vp.zoom,
          });
        },
        onMapClick: (coords) => {
          if (useMapStore.getState().radiusPickMode) {
            callbacksRef.current.onRadiusPick(coords.lat, coords.lng);
          }
        },
        onMarkerSelect: (listingId) => {
          callbacksRef.current.setSelectedListingId(listingId);
        },
        onClusterSelect: (cluster) => {
          adapter.setView(cluster.lat, cluster.lng, 13);
          callbacksRef.current.setViewport(cluster.lat, cluster.lng, 13);
        },
      });
      if (cancelled) {
        adapter.unmount();
        return;
      }
      setAdapterReadySeq((seq) => seq + 1);
    });

    return () => {
      cancelled = true;
      adapterRef.current?.unmount();
      adapterRef.current = null;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [engine]);

  // Sync map view when store lat/lng/zoom changes programmatically
  useEffect(() => {
    const adapter = adapterRef.current;
    if (!adapter) return;
    const st = adapter.getState();
    if (
      Math.abs(st.lat - lat) > 0.0005 ||
      Math.abs(st.lng - lng) > 0.0005 ||
      Math.abs(st.zoom - zoom) > 0.25
    ) {
      adapter.setView(lat, lng, zoom);
    }
  }, [lat, lng, zoom]);

  // Sync normal / satellite view mode
  useEffect(() => {
    adapterRef.current?.setMapType(mapType);
  }, [mapType, adapterReadySeq]);

  // Sync markers, hover scale, selection ring, area unit, density, satellite styling
  useEffect(() => {
    adapterRef.current?.setMarkers(listings, clusters, {
      mapType,
      areaUnit,
      density: markerDensity,
      hoveredListingId,
      selectedListingId,
    });
  }, [
    listings,
    clusters,
    mapType,
    areaUnit,
    markerDensity,
    hoveredListingId,
    selectedListingId,
    adapterReadySeq,
  ]);

  // Sync spatial layers
  useEffect(() => {
    let cancelled = false;
    const adapter = adapterRef.current;
    if (!adapter) return;
    for (const opt of LAYER_OPTIONS) {
      if (activeLayers.includes(opt.id)) {
        getSpatialLayer(opt.id).then((geojson) => {
          if (!cancelled && adapterRef.current === adapter) {
            adapter.setSpatialLayer(opt.id, geojson);
          }
        });
      } else {
        adapter.setSpatialLayer(opt.id, null);
      }
    }
    return () => {
      cancelled = true;
    };
  }, [activeLayers, adapterReadySeq]);

  // Sync 500m geodesic radius circle
  useEffect(() => {
    adapterRef.current?.setRadiusCircle(
      radiusFilter ? { lat: radiusFilter.lat, lng: radiusFilter.lng } : null,
      radiusFilter?.radiusM ?? 500
    );
  }, [radiusFilter, adapterReadySeq]);

  // Sync crosshair cursor mode
  useEffect(() => {
    adapterRef.current?.setRadiusPickMode(radiusPickMode);
  }, [radiusPickMode, adapterReadySeq]);

  // Resize map when left drawer toggles
  useEffect(() => {
    const timer = setTimeout(() => {
      adapterRef.current?.resize();
    }, 220);
    return () => clearTimeout(timer);
  }, [leftDrawerOpen]);

  return (
    <main className="fixed inset-0 top-[56px] z-map-canvas bg-surface-canvas">
      {/* Map Container */}
      <div
        ref={containerRef}
        id="map-canvas"
        data-testid="map-canvas-container"
        data-lat={lat}
        data-lng={lng}
        data-zoom={zoom}
        className={`w-full h-full ${
          radiusPickMode
            ? 'cursor-crosshair [&_.gis-price-marker]:pointer-events-none [&_.pt-cluster-marker]:pointer-events-none'
            : ''
        }`}
        aria-label="GIS 지도 캔버스"
      />

      {/* Radius Pick Mode Banner */}
      {radiusPickMode && (
        <div className="fixed top-[72px] left-1/2 -translate-x-1/2 z-map-controls px-4 py-2 rounded-pill bg-brand-primary text-white text-xs font-bold shadow-lg flex items-center gap-2">
          <Crosshair className="w-4 h-4" />
          <span>지도 위 원하는 지점을 클릭하면 반경 500m 매물을 검색합니다</span>
          <button
            type="button"
            onClick={() => setRadiusPickMode(false)}
            className="ml-1 underline"
          >
            취소
          </button>
        </div>
      )}

      {/* Top-Right Floating Controls (z-900, glassmorphism) */}
      <div className="fixed top-[70px] right-3 z-map-controls flex flex-col items-end gap-2">
        {/* Provider Switcher + Normal/Satellite Segment */}
        <div className="flex flex-wrap items-center gap-1.5 p-1.5 rounded-drawer bg-white/90 backdrop-blur-md border border-surface-border shadow-lg">
          <div className="flex items-center gap-1" role="group" aria-label="지도 공급자 선택">
            {ENGINE_OPTIONS.map((opt) => (
              <button
                key={opt.id}
                type="button"
                onClick={() => setEngine(opt.id)}
                aria-pressed={engine === opt.id}
                className={`min-h-[36px] px-2.5 rounded-input text-xs font-bold transition-colors ${
                  engine === opt.id
                    ? 'bg-brand-primary text-white'
                    : 'text-surface-text-secondary hover:bg-surface-panel-muted'
                }`}
              >
                {opt.label}
              </button>
            ))}
          </div>

          <div className="w-px h-5 bg-surface-border" />

          <div className="flex items-center gap-1" role="group" aria-label="지도 모드 선택">
            <button
              type="button"
              onClick={() => setMapType('normal')}
              aria-pressed={mapType === 'normal'}
              className={`min-h-[36px] px-2.5 rounded-input text-xs font-bold flex items-center gap-1 transition-colors ${
                mapType === 'normal'
                  ? 'bg-slate-900 text-white'
                  : 'text-surface-text-secondary hover:bg-surface-panel-muted'
              }`}
            >
              <MapIcon className="w-3.5 h-3.5" />
              일반
            </button>
            <button
              type="button"
              onClick={() => setMapType('satellite')}
              aria-pressed={mapType === 'satellite'}
              className={`min-h-[36px] px-2.5 rounded-input text-xs font-bold flex items-center gap-1 transition-colors ${
                mapType === 'satellite'
                  ? 'bg-slate-900 text-white'
                  : 'text-surface-text-secondary hover:bg-surface-panel-muted'
              }`}
            >
              <Satellite className="w-3.5 h-3.5" />
              위성
            </button>
          </div>
        </div>

        {/* Spatial Layers & 500m Radius Filter */}
        <div className="flex items-center gap-1.5">
          <button
            type="button"
            onClick={() => setLayerPanelOpen(!layerPanelOpen)}
            aria-expanded={layerPanelOpen}
            className={`min-h-[44px] px-3 rounded-card backdrop-blur-md border shadow-md flex items-center gap-1.5 text-xs font-bold transition-colors ${
              activeLayers.length > 0
                ? 'bg-brand-primary text-white border-brand-primary'
                : 'bg-white/90 text-surface-text-primary border-surface-border hover:bg-white'
            }`}
          >
            <Layers className="w-4 h-4" />
            <span>공간 레이어</span>
            {activeLayers.length > 0 && (
              <span
                data-testid="active-layer-count"
                className="px-1.5 py-0.5 rounded-pill bg-white text-brand-primary text-[11px] font-extrabold tabular-nums"
              >
                {activeLayers.length}
              </span>
            )}
          </button>

          <button
            type="button"
            onClick={() => setRadiusPickMode(!radiusPickMode)}
            aria-pressed={radiusPickMode}
            data-testid="radius-filter-btn"
            className={`min-h-[44px] px-3 rounded-card backdrop-blur-md border shadow-md flex items-center gap-1.5 text-xs font-bold transition-colors ${
              radiusPickMode || radiusFilter
                ? 'bg-brand-primary text-white border-brand-primary'
                : 'bg-white/90 text-surface-text-primary border-surface-border hover:bg-white'
            }`}
          >
            <Crosshair className="w-4 h-4" />
            <span>반경 500m</span>
          </button>
        </div>

        {/* Spatial Layer Dropdown */}
        {layerPanelOpen && (
          <div className="w-[210px] rounded-card bg-white/95 backdrop-blur-md border border-surface-border shadow-xl p-2 space-y-1">
            {LAYER_OPTIONS.map((layer) => {
              const active = activeLayers.includes(layer.id);
              return (
                <button
                  key={layer.id}
                  type="button"
                  onClick={() => toggleLayer(layer.id)}
                  aria-pressed={active}
                  className={`w-full min-h-[38px] px-2.5 rounded-input flex items-center justify-between text-xs font-semibold transition-colors ${
                    active
                      ? 'bg-brand-primary-soft text-brand-primary'
                      : 'text-surface-text-primary hover:bg-surface-panel-muted'
                  }`}
                >
                  <span>{layer.label}</span>
                  <span className="text-[11px] font-bold">{active ? 'ON' : 'OFF'}</span>
                </button>
              );
            })}
          </div>
        )}
      </div>

      {/* Bottom-Right Zoom & Location Controls (z-900) */}
      <div className="fixed bottom-5 right-3 z-map-controls flex flex-col items-end gap-2">
        <div className="flex flex-col rounded-card bg-white/90 backdrop-blur-md border border-surface-border shadow-lg overflow-hidden">
          <button
            type="button"
            onClick={() => setViewport(lat, lng, Math.min(20, zoom + 1))}
            aria-label="지도 확대"
            className="touch-target flex items-center justify-center hover:bg-surface-panel-muted border-b border-surface-border"
          >
            <Plus className="w-4 h-4" />
          </button>
          <button
            type="button"
            onClick={() => setViewport(lat, lng, Math.max(8, zoom - 1))}
            aria-label="지도 축소"
            className="touch-target flex items-center justify-center hover:bg-surface-panel-muted border-b border-surface-border"
          >
            <Minus className="w-4 h-4" />
          </button>
          <button
            type="button"
            onClick={() =>
              setViewport(CHEONGJU_CENTER.lat, CHEONGJU_CENTER.lng, CHEONGJU_CENTER.zoom)
            }
            aria-label="청주 중심으로 이동"
            title="청주 중심으로 이동"
            className="touch-target flex items-center justify-center hover:bg-surface-panel-muted"
          >
            <LocateFixed className="w-4 h-4 text-brand-primary" />
          </button>
        </div>

        <div className="px-2.5 py-1 rounded-pill bg-white/85 backdrop-blur-md border border-surface-border text-[11px] font-semibold text-surface-text-secondary tabular-nums shadow-sm">
          Zoom {Math.round(zoom)} · 500m 축척
        </div>
      </div>
    </main>
  );
}
