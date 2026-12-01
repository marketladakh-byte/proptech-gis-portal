import { MapLibreAdapter } from '@/lib/map-adapters/MapLibreAdapter';

export class GoogleAdapter extends MapLibreAdapter {
  constructor() {
    super('google');
  }
}
