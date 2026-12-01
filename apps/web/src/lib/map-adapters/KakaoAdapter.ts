import { MapLibreAdapter } from '@/lib/map-adapters/MapLibreAdapter';

export class KakaoAdapter extends MapLibreAdapter {
  constructor() {
    super('kakao');
  }
}
