import type { IMapEngineAdapter } from '@/lib/map-adapters/types';
import type { MapEngine } from '@/types/api';

/**
 * Lazy-loaded adapter factory preserving { lat, lng, zoom, layers, selectedListingId } across switches.
 */
export async function loadMapAdapter(engine: MapEngine): Promise<IMapEngineAdapter> {
  switch (engine) {
    case 'naver': {
      const { NaverAdapter } = await import('@/lib/map-adapters/NaverAdapter');
      return new NaverAdapter();
    }
    case 'kakao': {
      const { KakaoAdapter } = await import('@/lib/map-adapters/KakaoAdapter');
      return new KakaoAdapter();
    }
    case 'google': {
      const { GoogleAdapter } = await import('@/lib/map-adapters/GoogleAdapter');
      return new GoogleAdapter();
    }
    case 'maplibre':
    default: {
      const { MapLibreAdapter } = await import('@/lib/map-adapters/MapLibreAdapter');
      return new MapLibreAdapter('maplibre');
    }
  }
}
