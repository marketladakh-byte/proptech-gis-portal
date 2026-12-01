import type {
  AreaUnit,
  GeoJSONFeatureCollection,
  ListingSummary,
  MapEngine,
  MapViewType,
  MarkerDensity,
  RegionCluster,
  SpatialLayerId,
} from '@/types/api';

export interface MapMountOptions {
  lat: number;
  lng: number;
  zoom: number;
  mapType: MapViewType;
  onViewportChange?: (viewport: {
    lat: number;
    lng: number;
    zoom: number;
    bounds: { sw_lat: number; sw_lng: number; ne_lat: number; ne_lng: number };
  }) => void;
  onMapClick?: (coords: { lat: number; lng: number }) => void;
  onMarkerSelect?: (listingId: string) => void;
  onClusterSelect?: (cluster: RegionCluster) => void;
}

export interface MarkerRenderOptions {
  mapType: MapViewType;
  areaUnit: AreaUnit;
  density: MarkerDensity;
  hoveredListingId: string | null;
  selectedListingId: string | null;
}

export interface IMapEngineAdapter {
  readonly engine: MapEngine;
  mount(container: HTMLElement, options: MapMountOptions): Promise<void>;
  unmount(): void;
  setView(lat: number, lng: number, zoom: number): void;
  setMapType(mapType: MapViewType): void;
  setMarkers(
    listings: ListingSummary[],
    clusters: RegionCluster[],
    options: MarkerRenderOptions
  ): void;
  setSpatialLayer(layerId: SpatialLayerId, geojson: GeoJSONFeatureCollection | null): void;
  setRadiusCircle(center: { lat: number; lng: number } | null, radiusM: number): void;
  setRadiusPickMode(enabled: boolean): void;
  resize(): void;
  getState(): { lat: number; lng: number; zoom: number };
}
