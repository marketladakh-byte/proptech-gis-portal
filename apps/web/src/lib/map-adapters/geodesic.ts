import type { GeoJSONFeatureCollection } from '@/types/api';

/**
 * Generates a geodesic circle polygon GeoJSON FeatureCollection around (lat, lng).
 */
export function createGeodesicCirclePolygon(
  lat: number,
  lng: number,
  radiusM: number,
  steps = 64
): GeoJSONFeatureCollection {
  const earthRadius = 6_371_000;
  const latRad = (lat * Math.PI) / 180;
  const lngRad = (lng * Math.PI) / 180;
  const angularDist = radiusM / earthRadius;

  const coords: [number, number][] = [];
  for (let i = 0; i <= steps; i += 1) {
    const bearing = (2 * Math.PI * i) / steps;
    const sinLat2 =
      Math.sin(latRad) * Math.cos(angularDist) +
      Math.cos(latRad) * Math.sin(angularDist) * Math.cos(bearing);
    const lat2 = Math.asin(sinLat2);
    const y = Math.sin(bearing) * Math.sin(angularDist) * Math.cos(latRad);
    const x = Math.cos(angularDist) - Math.sin(latRad) * sinLat2;
    const lng2 = lngRad + Math.atan2(y, x);
    coords.push([(lng2 * 180) / Math.PI, (lat2 * 180) / Math.PI]);
  }

  return {
    type: 'FeatureCollection',
    features: [
      {
        type: 'Feature',
        geometry: {
          type: 'Polygon',
          coordinates: [coords],
        },
        properties: { radius_m: radiusM },
      },
    ],
  };
}
