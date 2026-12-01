import { create } from 'zustand';
import type {
  MapEngine,
  MapViewType,
  MarkerDensity,
  SpatialLayerId,
} from '@/types/api';
import { CHEONGJU_CENTER } from '@/lib/seed-data';

export interface RadiusFilterState {
  lat: number;
  lng: number;
  radiusM: number;
}

export interface MapState {
  lat: number;
  lng: number;
  zoom: number;
  engine: MapEngine;
  mapType: MapViewType;
  activeLayers: SpatialLayerId[];
  radiusFilter: RadiusFilterState | null;
  radiusPickMode: boolean;
  hoveredListingId: string | null;
  selectedListingId: string | null;
  markerDensity: MarkerDensity;
  setViewport: (lat: number, lng: number, zoom: number) => void;
  setEngine: (engine: MapEngine) => void;
  setMapType: (mapType: MapViewType) => void;
  toggleLayer: (layer: SpatialLayerId) => void;
  setRadiusPickMode: (enabled: boolean) => void;
  setRadiusFilter: (filter: RadiusFilterState | null) => void;
  setHoveredListingId: (id: string | null) => void;
  setSelectedListingId: (id: string | null) => void;
  setMarkerDensity: (density: MarkerDensity) => void;
  resetMap: () => void;
}

export const useMapStore = create<MapState>((set) => ({
  lat: CHEONGJU_CENTER.lat,
  lng: CHEONGJU_CENTER.lng,
  zoom: CHEONGJU_CENTER.zoom,
  engine: 'maplibre',
  mapType: 'normal',
  activeLayers: [],
  radiusFilter: null,
  radiusPickMode: false,
  hoveredListingId: null,
  selectedListingId: null,
  markerDensity: 'price_area',

  setViewport: (lat, lng, zoom) => set({ lat, lng, zoom }),
  setEngine: (engine) => set({ engine }),
  setMapType: (mapType) => set({ mapType }),
  toggleLayer: (layer) =>
    set((state) => ({
      activeLayers: state.activeLayers.includes(layer)
        ? state.activeLayers.filter((l) => l !== layer)
        : [...state.activeLayers, layer],
    })),
  setRadiusPickMode: (radiusPickMode) => set({ radiusPickMode }),
  setRadiusFilter: (radiusFilter) => set({ radiusFilter, radiusPickMode: false }),
  setHoveredListingId: (hoveredListingId) => set({ hoveredListingId }),
  setSelectedListingId: (selectedListingId) => set({ selectedListingId }),
  setMarkerDensity: (markerDensity) => set({ markerDensity }),
  resetMap: () =>
    set({
      lat: CHEONGJU_CENTER.lat,
      lng: CHEONGJU_CENTER.lng,
      zoom: CHEONGJU_CENTER.zoom,
      activeLayers: [],
      radiusFilter: null,
      radiusPickMode: false,
      hoveredListingId: null,
      selectedListingId: null,
    }),
}));
