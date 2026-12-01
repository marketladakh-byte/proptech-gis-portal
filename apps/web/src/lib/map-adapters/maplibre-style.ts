import type { StyleSpecification } from 'maplibre-gl';
import type { MapEngine, MapViewType } from '@/types/api';

/**
 * Self-contained inline MapLibre style (zero external tile dependencies)
 * providing crisp GIS vector context for Cheongju & Ochang in both normal and satellite modes.
 */
export function createInlineMapStyle(engine: MapEngine, viewType: MapViewType): StyleSpecification {
  const isSat = viewType === 'satellite';

  const bgColor = isSat
    ? '#0F172A'
    : engine === 'naver'
      ? '#F3F6FA'
      : engine === 'kakao'
        ? '#F6F5F0'
        : engine === 'google'
          ? '#F1F4F8'
          : '#F1F5F9';

  const landColor = isSat ? '#162033' : '#E8EEF5';
  const riverColor = isSat ? '#0C2D48' : '#BFDBFE';
  const roadColor = isSat ? '#334155' : '#FFFFFF';
  const arterialColor = isSat ? '#475569' : '#CBD5E1';
  const parkColor = isSat ? '#13382C' : '#DCFCE7';

  return {
    version: 8,
    name: `proptech-${engine}-${viewType}`,
    sources: {
      'cheongju-base': {
        type: 'geojson',
        data: {
          type: 'FeatureCollection',
          features: [
            // Cheongju urban basin
            {
              type: 'Feature',
              properties: { kind: 'land' },
              geometry: {
                type: 'Polygon',
                coordinates: [
                  [
                    [127.25, 36.55],
                    [127.62, 36.55],
                    [127.62, 36.78],
                    [127.25, 36.78],
                    [127.25, 36.55],
                  ],
                ],
              },
            },
            // Musimcheon Stream (무심천)
            {
              type: 'Feature',
              properties: { kind: 'river' },
              geometry: {
                type: 'LineString',
                coordinates: [
                  [127.495, 36.57],
                  [127.486, 36.615],
                  [127.482, 36.645],
                  [127.468, 36.685],
                  [127.448, 36.735],
                ],
              },
            },
            // Ochang Lake Park & Cheongju greenbelt
            {
              type: 'Feature',
              properties: { kind: 'park' },
              geometry: {
                type: 'Polygon',
                coordinates: [
                  [
                    [127.424, 36.709],
                    [127.434, 36.709],
                    [127.434, 36.716],
                    [127.424, 36.716],
                    [127.424, 36.709],
                  ],
                ],
              },
            },
            // Major arterials: Jikji-daero / Sajik-daero / Ochang-daero
            {
              type: 'Feature',
              properties: { kind: 'arterial' },
              geometry: {
                type: 'LineString',
                coordinates: [
                  [127.32, 36.638],
                  [127.43, 36.64],
                  [127.489, 36.642],
                  [127.55, 36.635],
                ],
              },
            },
            {
              type: 'Feature',
              properties: { kind: 'road' },
              geometry: {
                type: 'LineString',
                coordinates: [
                  [127.428, 36.6],
                  [127.429, 36.642],
                  [127.429, 36.715],
                  [127.43, 36.75],
                ],
              },
            },
            {
              type: 'Feature',
              properties: { kind: 'road' },
              geometry: {
                type: 'LineString',
                coordinates: [
                  [127.38, 36.712],
                  [127.43, 36.713],
                  [127.48, 36.712],
                ],
              },
            },
          ],
        },
      },
    },
    layers: [
      {
        id: 'background',
        type: 'background',
        paint: {
          'background-color': bgColor,
        },
      },
      {
        id: 'land-base',
        type: 'fill',
        source: 'cheongju-base',
        filter: ['==', ['get', 'kind'], 'land'],
        paint: {
          'fill-color': landColor,
          'fill-opacity': isSat ? 0.55 : 0.45,
        },
      },
      {
        id: 'parks-base',
        type: 'fill',
        source: 'cheongju-base',
        filter: ['==', ['get', 'kind'], 'park'],
        paint: {
          'fill-color': parkColor,
          'fill-opacity': 0.85,
        },
      },
      {
        id: 'river-base',
        type: 'line',
        source: 'cheongju-base',
        filter: ['==', ['get', 'kind'], 'river'],
        paint: {
          'line-color': riverColor,
          'line-width': 10,
          'line-opacity': 0.9,
        },
      },
      {
        id: 'roads-base',
        type: 'line',
        source: 'cheongju-base',
        filter: ['==', ['get', 'kind'], 'road'],
        paint: {
          'line-color': roadColor,
          'line-width': 4,
        },
      },
      {
        id: 'arterials-base',
        type: 'line',
        source: 'cheongju-base',
        filter: ['==', ['get', 'kind'], 'arterial'],
        paint: {
          'line-color': arterialColor,
          'line-width': 6,
        },
      },
    ],
  };
}
