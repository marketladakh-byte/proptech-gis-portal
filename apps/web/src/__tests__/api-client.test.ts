import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest';
import {
  HttpError,
  calculateLoanAndFee,
  createListing,
  generateB2BCopy,
  getRadiusListings,
  getViewportListings,
  haversineDistanceMeters,
  parseNLQueryOffline,
  updateListingStatus,
} from '@/lib/api-client';
import { createGeodesicCirclePolygon } from '@/lib/map-adapters/geodesic';

describe('api-client & geospatial helpers', () => {
  beforeEach(() => {
    // Force offline fallback path in unit tests without network dependency
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('offline')));
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('computes haversine distance accurately', () => {
    const distSame = haversineDistanceMeters(36.7134, 127.4295, 36.7134, 127.4295);
    expect(distSame).toBe(0);

    // ~240m between Ochang Lotte Castle and Centopia
    const dist = haversineDistanceMeters(36.7134, 127.4295, 36.7112, 127.4268);
    expect(dist).toBeGreaterThan(200);
    expect(dist).toBeLessThan(400);
  });

  it('generates a closed 500m geodesic circle polygon', () => {
    const fc = createGeodesicCirclePolygon(36.7134, 127.4295, 500, 32);
    expect(fc.type).toBe('FeatureCollection');
    expect(fc.features).toHaveLength(1);
    const coords = fc.features[0].geometry.coordinates as [number, number][][];
    expect(coords[0]).toHaveLength(33);
    expect(coords[0][0][0]).toBeCloseTo(coords[0][32][0], 6);
    expect(coords[0][0][1]).toBeCloseTo(coords[0][32][1], 6);
  });

  it('returns clusters for zoom <= 11 and listings for zoom >= 12', async () => {
    const clusterRes = await getViewportListings({
      sw_lat: 36.5,
      sw_lng: 127.3,
      ne_lat: 36.8,
      ne_lng: 127.6,
      zoom: 10,
    });
    expect(clusterRes.mode).toBe('clusters');
    expect(clusterRes.clusters?.length).toBeGreaterThan(0);

    const listingRes = await getViewportListings({
      sw_lat: 36.5,
      sw_lng: 127.3,
      ne_lat: 36.8,
      ne_lng: 127.6,
      zoom: 13,
      safety_only: true,
    });
    expect(listingRes.mode).toBe('listings');
    expect(listingRes.listings?.every((l) => l.safety_grade === 'SAFE')).toBe(true);
  });

  it('filters listings within 500m radius sorted by distance', async () => {
    const res = await getRadiusListings({
      lat: 36.7134,
      lng: 127.4295,
      radius_m: 500,
    });
    expect(res.total).toBeGreaterThanOrEqual(2);
    for (let i = 1; i < res.listings.length; i += 1) {
      expect(res.listings[i].dist_m ?? 0).toBeGreaterThanOrEqual(
        res.listings[i - 1].dist_m ?? 0
      );
    }
  });

  it('parses Korean NL query into structured spatial filters', () => {
    const parsed = parseNLQueryOffline('오창읍 전세 3억 이하 안전 매물');
    expect(parsed.parsed.region).toBe('오창읍');
    expect(parsed.parsed.deal_type).toBe('JEONSE');
    expect(parsed.parsed.max_deposit_krw).toBe(300_000_000);
    expect(parsed.parsed.safety_only).toBe(true);
    expect(parsed.results.every((r) => r.eupmyeondong === '오창읍')).toBe(true);
  });

  it('calculates loan and statutory brokerage fee', async () => {
    const res = await calculateLoanAndFee({
      deal_type: 'SALE',
      deposit_krw: 600_000_000,
      equity_krw: 200_000_000,
      annual_rate_pct: 4.0,
      term_years: 30,
    });
    expect(res.required_loan_krw).toBe(400_000_000);
    expect(res.ltv_pct).toBeCloseTo(66.7, 1);
    expect(res.monthly_payment_krw).toBeGreaterThan(1_800_000);
    expect(res.brokerage_fee_krw).toBe(2_400_000);
  });

  it('returns finite monthly_payment_krw when term_years <= 0', async () => {
    const zeroTerm = await calculateLoanAndFee({
      deal_type: 'JEONSE',
      deposit_krw: 300_000_000,
      equity_krw: 100_000_000,
      annual_rate_pct: 3.5,
      term_years: 0,
    });
    expect(Number.isFinite(zeroTerm.monthly_payment_krw)).toBe(true);
    expect(zeroTerm.monthly_payment_krw).toBeGreaterThan(0);

    const negTerm = await calculateLoanAndFee({
      deal_type: 'JEONSE',
      deposit_krw: 300_000_000,
      equity_krw: 100_000_000,
      annual_rate_pct: 3.5,
      term_years: -5,
    });
    expect(Number.isFinite(negTerm.monthly_payment_krw)).toBe(true);
    expect(negTerm.monthly_payment_krw).toBe(zeroTerm.monthly_payment_krw);
  });

  it('filters prohibited exaggerated terms in B2B copywriter', async () => {
    const res = await generateB2BCopy({
      title: '무조건 100% 대박 오창 신축 전세',
      features: ['남향', '학세권'],
      deal_type: 'JEONSE',
      area_sqm: 84.9,
      deposit_krw: 270_000_000,
    });
    expect(res.filtered_terms).toContain('무조건');
    expect(res.filtered_terms).toContain('100%');
    expect(res.filtered_terms).toContain('대박');
    expect(res.copy).not.toContain('무조건');
  });

  it('propagates HttpError on HTTP 4xx/5xx from createListing and updateListingStatus', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: false,
        status: 422,
        json: async () => ({ message: 'Invalid PNU format', error: 'ValidationError' }),
      })
    );

    const payload = {
      pnu: 'invalid',
      dong_ho: '101동 101호',
      building_name: '테스트 단지',
      road_address: '충북 청주시',
      source_type: 'B2B_AGENT' as const,
      deal_type: 'JEONSE' as const,
      deposit_krw: 200_000_000,
      exclusive_area_sqm: 84.9,
      title: '테스트 매물',
    };

    await expect(createListing(payload)).rejects.toMatchObject({
      name: 'HttpError',
      status: 422,
      message: 'Invalid PNU format',
      body: { message: 'Invalid PNU format', error: 'ValidationError' },
    });

    await expect(
      updateListingStatus('11111111-1111-4111-8111-111111111101', { status: 'SOLD' })
    ).rejects.toBeInstanceOf(HttpError);
  });

  it('falls back to offline mock in createListing only on genuine network errors', async () => {
    const res = await createListing({
      pnu: '4311425021108810099',
      dong_ho: '103동 1102호',
      building_name: '오창 더샵 센트럴',
      road_address: '충북 청주시 청원구 오창읍 과학산업2로 100',
      source_type: 'B2B_AGENT',
      deal_type: 'JEONSE',
      deposit_krw: 260_000_000,
      exclusive_area_sqm: 84.9,
      title: '오프라인 테스트 매물',
    });
    expect(res.status).toBe('ACTIVE');
    expect(res.safety_grade).toBe('SAFE');
  });
});
