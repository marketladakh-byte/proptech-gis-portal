import React from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MapCanvas } from '@/components/MapCanvas';
import * as ProviderAdapters from '@/lib/map-adapters/ProviderAdapters';
import type { IMapEngineAdapter } from '@/lib/map-adapters/types';
import { SEED_LISTINGS } from '@/lib/seed-data';
import { useMapStore } from '@/stores/useMapStore';
import { useUIStore } from '@/stores/useUIStore';
import type { MapEngine } from '@/types/api';

function createSpyAdapter(engine: MapEngine): IMapEngineAdapter {
  let state = { lat: 36.6424, lng: 127.489, zoom: 13 };
  return {
    engine,
    mount: vi.fn(async (_container, options) => {
      await Promise.resolve();
      state = { lat: options.lat, lng: options.lng, zoom: options.zoom };
    }),
    unmount: vi.fn(),
    setView: vi.fn((lat, lng, zoom) => {
      state = { lat, lng, zoom };
    }),
    setMapType: vi.fn(),
    setMarkers: vi.fn(),
    setSpatialLayer: vi.fn(),
    setRadiusCircle: vi.fn(),
    setRadiusPickMode: vi.fn(),
    resize: vi.fn(),
    getState: vi.fn(() => state),
  };
}

describe('MapCanvas async adapter mount & engine switch sync', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('offline')));
    useUIStore.setState({
      areaUnit: 'pyeong',
      leftDrawerOpen: true,
      appHubOpen: false,
      favoritesOnly: false,
      role: 'BUYER',
    });
    useMapStore.getState().resetMap();
  });

  it('re-applies markers, spatial layers, radius circle, and mapType after async mount and engine switch', async () => {
    const adapters = new Map<MapEngine, IMapEngineAdapter>();
    vi.spyOn(ProviderAdapters, 'loadMapAdapter').mockImplementation(async (engine) => {
      const adapter = createSpyAdapter(engine);
      adapters.set(engine, adapter);
      return adapter;
    });

    useMapStore.setState({
      engine: 'maplibre',
      mapType: 'satellite',
      activeLayers: ['cadastral'],
      radiusFilter: { lat: 36.7134, lng: 127.4295, radiusM: 500 },
      selectedListingId: SEED_LISTINGS[0].id,
    });

    render(
      <MapCanvas listings={SEED_LISTINGS} clusters={[]} onRadiusPick={vi.fn()} />
    );

    await waitFor(() => {
      const initial = adapters.get('maplibre');
      expect(initial).toBeDefined();
      expect(initial!.setMarkers).toHaveBeenCalledWith(
        SEED_LISTINGS,
        [],
        expect.objectContaining({
          mapType: 'satellite',
          selectedListingId: SEED_LISTINGS[0].id,
        })
      );
      expect(initial!.setSpatialLayer).toHaveBeenCalledWith(
        'cadastral',
        expect.objectContaining({ type: 'FeatureCollection' })
      );
      expect(initial!.setRadiusCircle).toHaveBeenCalledWith(
        { lat: 36.7134, lng: 127.4295 },
        500
      );
      expect(initial!.setMapType).toHaveBeenCalledWith('satellite');
    });

    fireEvent.click(screen.getByRole('button', { name: '네이버' }));

    await waitFor(() => {
      const maplibreAdapter = adapters.get('maplibre');
      const naverAdapter = adapters.get('naver');
      expect(maplibreAdapter!.unmount).toHaveBeenCalled();
      expect(naverAdapter).toBeDefined();
      expect(naverAdapter!.mount).toHaveBeenCalled();
      expect(naverAdapter!.setMapType).toHaveBeenCalledWith('satellite');
      expect(naverAdapter!.setMarkers).toHaveBeenCalledWith(
        SEED_LISTINGS,
        [],
        expect.objectContaining({
          mapType: 'satellite',
          selectedListingId: SEED_LISTINGS[0].id,
        })
      );
      expect(naverAdapter!.setSpatialLayer).toHaveBeenCalledWith(
        'cadastral',
        expect.objectContaining({ type: 'FeatureCollection' })
      );
      expect(naverAdapter!.setRadiusCircle).toHaveBeenCalledWith(
        { lat: 36.7134, lng: 127.4295 },
        500
      );
    });
  });
});
