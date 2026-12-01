import maplibregl from 'maplibre-gl';
import type {
  GeoJSONFeatureCollection,
  ListingSummary,
  MapEngine,
  MapViewType,
  RegionCluster,
  SpatialLayerId,
} from '@/types/api';
import {
  formatArea,
  formatKRW,
  formatListingPrice,
  getDealTypeColor,
} from '@/lib/formatters';
import { createGeodesicCirclePolygon } from '@/lib/map-adapters/geodesic';
import { createInlineMapStyle } from '@/lib/map-adapters/maplibre-style';
import type {
  IMapEngineAdapter,
  MapMountOptions,
  MarkerRenderOptions,
} from '@/lib/map-adapters/types';

const LAYER_COLORS: Record<SpatialLayerId, { fill: string; stroke: string; opacity: number }> = {
  cadastral: { fill: '#64748B', stroke: '#334155', opacity: 0.28 },
  price_h3: { fill: '#EF4444', stroke: '#B91C1C', opacity: 0.35 },
  school_districts: { fill: '#2563EB', stroke: '#1D4ED8', opacity: 0.25 },
  poi: { fill: '#0D9488', stroke: '#0F766E', opacity: 0.45 },
};

export class MapLibreAdapter implements IMapEngineAdapter {
  public readonly engine: MapEngine;
  protected map: maplibregl.Map | null = null;
  protected markers: maplibregl.Marker[] = [];
  protected options: MapMountOptions | null = null;
  protected currentState = { lat: 36.6424, lng: 127.489, zoom: 13 };
  protected mapLoaded = false;
  protected pendingLayers = new Map<SpatialLayerId, GeoJSONFeatureCollection | null>();
  protected pendingRadius: { center: { lat: number; lng: number } | null; radiusM: number } | null =
    null;

  constructor(engine: MapEngine = 'maplibre') {
    this.engine = engine;
  }

  public async mount(container: HTMLElement, options: MapMountOptions): Promise<void> {
    this.options = options;
    this.currentState = { lat: options.lat, lng: options.lng, zoom: options.zoom };

    try {
      const map = new maplibregl.Map({
        container,
        style: createInlineMapStyle(this.engine, options.mapType),
        center: [options.lng, options.lat],
        zoom: options.zoom,
        attributionControl: false,
      });

      this.map = map;

      map.on('load', () => {
        this.mapLoaded = true;
        this.pendingLayers.forEach((geojson, layerId) => {
          this.applySpatialLayer(layerId, geojson);
        });
        this.pendingLayers.clear();
        if (this.pendingRadius) {
          this.applyRadiusCircle(this.pendingRadius.center, this.pendingRadius.radiusM);
          this.pendingRadius = null;
        }
      });

      map.on('moveend', () => {
        if (!this.map) return;
        const center = this.map.getCenter();
        const zoom = this.map.getZoom();
        const bounds = this.map.getBounds();
        this.currentState = { lat: center.lat, lng: center.lng, zoom };
        this.options?.onViewportChange?.({
          lat: center.lat,
          lng: center.lng,
          zoom,
          bounds: {
            sw_lat: bounds.getSouthWest().lat,
            sw_lng: bounds.getSouthWest().lng,
            ne_lat: bounds.getNorthEast().lat,
            ne_lng: bounds.getNorthEast().lng,
          },
        });
      });

      map.on('click', (e) => {
        this.options?.onMapClick?.({ lat: e.lngLat.lat, lng: e.lngLat.lng });
      });
    } catch {
      // Fallback gracefully in environments without WebGL (e.g. unit tests)
      this.map = null;
    }
  }

  public unmount(): void {
    this.clearMarkers();
    if (this.map) {
      this.map.remove();
      this.map = null;
    }
    this.mapLoaded = false;
  }

  public setView(lat: number, lng: number, zoom: number): void {
    this.currentState = { lat, lng, zoom };
    if (this.map) {
      this.map.jumpTo({ center: [lng, lat], zoom });
    }
  }

  public setMapType(mapType: MapViewType): void {
    if (!this.map) return;
    this.mapLoaded = false;
    this.map.setStyle(createInlineMapStyle(this.engine, mapType));
    this.map.once('styledata', () => {
      this.mapLoaded = true;
      this.pendingLayers.forEach((geojson, layerId) => {
        this.applySpatialLayer(layerId, geojson);
      });
    });
  }

  public setMarkers(
    listings: ListingSummary[],
    clusters: RegionCluster[],
    renderOptions: MarkerRenderOptions
  ): void {
    this.clearMarkers();
    if (!this.map) return;

    if (clusters.length > 0) {
      for (const cluster of clusters) {
        const el = document.createElement('button');
        el.type = 'button';
        el.className = 'pt-cluster-marker';
        el.style.cssText = [
          'background:#2563EB',
          'color:#FFFFFF',
          'border:2px solid #FFFFFF',
          'border-radius:9999px',
          'padding:6px 12px',
          'font-size:12px',
          'font-weight:800',
          'box-shadow:0 4px 12px rgba(15,23,42,0.28)',
          'cursor:pointer',
          'font-variant-numeric:tabular-nums',
          'white-space:nowrap',
        ].join(';');
        el.textContent = `${cluster.eupmyeondong} · ${cluster.listing_count}건 (${formatKRW(
          cluster.avg_deposit_krw,
          true
        )})`;
        el.addEventListener('click', (ev) => {
          ev.stopPropagation();
          this.options?.onClusterSelect?.(cluster);
        });

        const marker = new maplibregl.Marker({ element: el })
          .setLngLat([cluster.lng, cluster.lat])
          .addTo(this.map);
        this.markers.push(marker);
      }
      return;
    }

    const isSat = renderOptions.mapType === 'satellite';

    for (const listing of listings) {
      const isHovered = renderOptions.hoveredListingId === listing.id;
      const isSelected = renderOptions.selectedListingId === listing.id;
      const dealColor = getDealTypeColor(listing.deal_type);

      const el = document.createElement('button');
      el.type = 'button';
      el.className = 'gis-price-marker';
      el.setAttribute('data-testid', 'map-price-marker');
      el.setAttribute('data-listing-id', listing.id);
      el.setAttribute('aria-label', `${listing.building_name} ${listing.deal_type}`);

      const bg = isSat ? '#0F172A' : dealColor;
      const border = isSelected
        ? '2.5px solid #0F172A'
        : isSat
          ? '2px solid #FFFFFF'
          : '1.5px solid #FFFFFF';
      const shadow = isSat
        ? '0 2px 10px rgba(15, 23, 42, 0.85)'
        : '0 3px 10px rgba(15, 23, 42, 0.25)';

      if (renderOptions.density === 'color_pin') {
        el.style.cssText = [
          `width:18px`,
          `height:18px`,
          `border-radius:9999px`,
          `background:${bg}`,
          `border:${border}`,
          `box-shadow:${shadow}`,
          `cursor:pointer`,
          `transition:transform 150ms ease`,
          `transform:${isHovered || isSelected ? 'scale(1.12)' : 'scale(1)'}`,
        ].join(';');
      } else {
        const priceText = formatListingPrice(
          listing.deal_type,
          listing.deposit_krw,
          listing.monthly_rent_krw,
          true
        );
        const label =
          renderOptions.density === 'price_area'
            ? `${priceText} · ${formatArea(listing.exclusive_area_sqm, renderOptions.areaUnit)}`
            : priceText;

        el.style.cssText = [
          `background:${bg}`,
          `color:#FFFFFF`,
          `border:${border}`,
          `border-radius:9999px`,
          `padding:5px 10px`,
          `font-size:12px`,
          `font-weight:800`,
          `line-height:1.2`,
          `letter-spacing:-0.01em`,
          `font-variant-numeric:tabular-nums`,
          `white-space:nowrap`,
          `box-shadow:${shadow}`,
          `cursor:pointer`,
          `transition:transform 150ms ease`,
          `transform:${isHovered || isSelected ? 'scale(1.12)' : 'scale(1)'}`,
          isSelected ? 'outline:4px solid rgba(37,99,235,0.35)' : '',
        ]
          .filter(Boolean)
          .join(';');
        el.textContent = label;
      }

      el.addEventListener('click', (ev) => {
        ev.stopPropagation();
        this.options?.onMarkerSelect?.(listing.id);
      });

      const marker = new maplibregl.Marker({ element: el })
        .setLngLat([listing.lng, listing.lat])
        .addTo(this.map);
      this.markers.push(marker);
    }
  }

  public setSpatialLayer(
    layerId: SpatialLayerId,
    geojson: GeoJSONFeatureCollection | null
  ): void {
    this.pendingLayers.set(layerId, geojson);
    if (!this.map || !this.mapLoaded) return;
    this.applySpatialLayer(layerId, geojson);
  }

  protected applySpatialLayer(
    layerId: SpatialLayerId,
    geojson: GeoJSONFeatureCollection | null
  ): void {
    if (!this.map) return;
    const sourceId = `layer-src-${layerId}`;
    const fillLayerId = `layer-fill-${layerId}`;
    const lineLayerId = `layer-line-${layerId}`;
    const circleLayerId = `layer-circle-${layerId}`;

    if (!geojson) {
      if (this.map.getLayer(fillLayerId)) this.map.removeLayer(fillLayerId);
      if (this.map.getLayer(lineLayerId)) this.map.removeLayer(lineLayerId);
      if (this.map.getLayer(circleLayerId)) this.map.removeLayer(circleLayerId);
      if (this.map.getSource(sourceId)) this.map.removeSource(sourceId);
      return;
    }

    const existing = this.map.getSource(sourceId) as maplibregl.GeoJSONSource | undefined;
    if (existing) {
      existing.setData(geojson as GeoJSON.FeatureCollection);
      return;
    }

    const palette = LAYER_COLORS[layerId];
    this.map.addSource(sourceId, {
      type: 'geojson',
      data: geojson as GeoJSON.FeatureCollection,
    });

    if (layerId === 'poi') {
      this.map.addLayer({
        id: circleLayerId,
        type: 'circle',
        source: sourceId,
        paint: {
          'circle-radius': 8,
          'circle-color': palette.fill,
          'circle-stroke-color': '#FFFFFF',
          'circle-stroke-width': 2,
        },
      });
    } else {
      this.map.addLayer({
        id: fillLayerId,
        type: 'fill',
        source: sourceId,
        paint: {
          'fill-color': palette.fill,
          'fill-opacity': palette.opacity,
        },
      });
      this.map.addLayer({
        id: lineLayerId,
        type: 'line',
        source: sourceId,
        paint: {
          'line-color': palette.stroke,
          'line-width': 2,
        },
      });
    }
  }

  public setRadiusCircle(center: { lat: number; lng: number } | null, radiusM: number): void {
    if (!this.map || !this.mapLoaded) {
      this.pendingRadius = { center, radiusM };
      return;
    }
    this.applyRadiusCircle(center, radiusM);
  }

  protected applyRadiusCircle(
    center: { lat: number; lng: number } | null,
    radiusM: number
  ): void {
    if (!this.map) return;
    const sourceId = 'radius-filter-src';
    const fillId = 'radius-filter-fill';
    const lineId = 'radius-filter-line';

    if (!center) {
      if (this.map.getLayer(fillId)) this.map.removeLayer(fillId);
      if (this.map.getLayer(lineId)) this.map.removeLayer(lineId);
      if (this.map.getSource(sourceId)) this.map.removeSource(sourceId);
      return;
    }

    const polygon = createGeodesicCirclePolygon(center.lat, center.lng, radiusM);
    const existing = this.map.getSource(sourceId) as maplibregl.GeoJSONSource | undefined;
    if (existing) {
      existing.setData(polygon as GeoJSON.FeatureCollection);
      return;
    }

    this.map.addSource(sourceId, {
      type: 'geojson',
      data: polygon as GeoJSON.FeatureCollection,
    });
    this.map.addLayer({
      id: fillId,
      type: 'fill',
      source: sourceId,
      paint: {
        'fill-color': '#2563EB',
        'fill-opacity': 0.16,
      },
    });
    this.map.addLayer({
      id: lineId,
      type: 'line',
      source: sourceId,
      paint: {
        'line-color': '#2563EB',
        'line-width': 2.5,
        'line-dasharray': [2, 2],
      },
    });
  }

  public setRadiusPickMode(enabled: boolean): void {
    if (!this.map) return;
    this.map.getCanvas().style.cursor = enabled ? 'crosshair' : '';
  }

  public resize(): void {
    this.map?.resize();
  }

  public getState(): { lat: number; lng: number; zoom: number } {
    return { ...this.currentState };
  }

  protected clearMarkers(): void {
    for (const marker of this.markers) {
      marker.remove();
    }
    this.markers = [];
  }
}
