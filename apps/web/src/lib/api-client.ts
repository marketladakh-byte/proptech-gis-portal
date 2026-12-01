import type {
  AVMEstimateRequest,
  AVMEstimateResponse,
  B2BCopyRequest,
  B2BCopyResponse,
  CreateListingRequest,
  CreateListingResponse,
  DealType,
  GeoJSONFeatureCollection,
  HealthResponse,
  ListingDetailResponse,
  ListingSummary,
  LoanFeeCalcRequest,
  LoanFeeCalcResponse,
  NLSearchRequest,
  NLSearchResponse,
  RadiusResponse,
  SpatialLayerId,
  UpdateListingStatusRequest,
  UpdateListingStatusResponse,
  ViewportResponse,
} from '@/types/api';
import {
  buildSeedListingDetail,
  buildSeedSpatialLayer,
  CHEONGJU_CENTER,
  OCHANG_CENTER,
  SEED_CLUSTERS,
  SEED_LISTINGS,
} from '@/lib/seed-data';

const API_BASE =
  typeof window === 'undefined'
    ? process.env.NEXT_PUBLIC_CORE_API_URL || 'http://localhost:8080'
    : '';

const AI_BASE =
  typeof window === 'undefined'
    ? process.env.NEXT_PUBLIC_AI_API_URL || 'http://localhost:8000'
    : '';

// Mutable in-memory store for offline demo mutations
let offlineCreatedListings: ListingSummary[] = [];

export function haversineDistanceMeters(
  lat1: number,
  lng1: number,
  lat2: number,
  lng2: number
): number {
  const R = 6_371_000;
  const toRad = (deg: number) => (deg * Math.PI) / 180;
  const dLat = toRad(lat2 - lat1);
  const dLng = toRad(lng2 - lng1);
  const a =
    Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos(toRad(lat1)) * Math.cos(toRad(lat2)) * Math.sin(dLng / 2) * Math.sin(dLng / 2);
  const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
  return R * c;
}

export class HttpError extends Error {
  status: number;
  body?: unknown;

  constructor(status: number, message: string, body?: unknown) {
    super(message);
    this.name = 'HttpError';
    this.status = status;
    this.body = body;
  }
}

async function fetchJsonWithTimeout<T>(
  url: string,
  init?: RequestInit,
  timeoutMs = 2500
): Promise<T> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  try {
    const res = await fetch(url, {
      ...init,
      signal: controller.signal,
      headers: {
        'Content-Type': 'application/json',
        ...(init?.headers || {}),
      },
    });
    if (!res.ok) {
      let body: unknown;
      let message = `HTTP ${res.status}`;
      try {
        body = await res.json();
        if (body && typeof body === 'object') {
          const record = body as Record<string, unknown>;
          if (typeof record.message === 'string' && record.message.trim()) {
            message = record.message;
          } else if (typeof record.error === 'string' && record.error.trim()) {
            message = record.error;
          }
        }
      } catch {
        // Ignore non-JSON error bodies
      }
      throw new HttpError(res.status, message, body);
    }
    return (await res.json()) as T;
  } finally {
    clearTimeout(timer);
  }
}

export function getAllOfflineListings(): ListingSummary[] {
  return [...offlineCreatedListings, ...SEED_LISTINGS];
}

export async function getHealth(): Promise<HealthResponse> {
  try {
    return await fetchJsonWithTimeout<HealthResponse>(`${API_BASE}/health`);
  } catch {
    return { status: 'offline-fallback', db: 'seed', redis: 'seed' };
  }
}

export interface ViewportParams {
  sw_lat: number;
  sw_lng: number;
  ne_lat: number;
  ne_lng: number;
  zoom: number;
  deal_type?: DealType | '';
  max_deposit?: number;
  safety_only?: boolean;
  region?: string;
}

export async function getViewportListings(params: ViewportParams): Promise<ViewportResponse> {
  const qs = new URLSearchParams({
    sw_lat: String(params.sw_lat),
    sw_lng: String(params.sw_lng),
    ne_lat: String(params.ne_lat),
    ne_lng: String(params.ne_lng),
    zoom: String(Math.round(params.zoom)),
  });
  if (params.deal_type) qs.set('deal_type', params.deal_type);
  if (params.max_deposit && params.max_deposit > 0) qs.set('max_deposit', String(params.max_deposit));
  if (params.safety_only) qs.set('safety_only', 'true');
  if (params.region) qs.set('region', params.region);

  try {
    return await fetchJsonWithTimeout<ViewportResponse>(
      `${API_BASE}/api/v1/listings/viewport?${qs.toString()}`
    );
  } catch {
    if (params.zoom <= 11) {
      return {
        mode: 'clusters',
        clusters: SEED_CLUSTERS,
        total: SEED_CLUSTERS.reduce((acc, c) => acc + c.listing_count, 0),
      };
    }

    const filtered = getAllOfflineListings().filter((item) => {
      if (params.deal_type && item.deal_type !== params.deal_type) return false;
      if (params.safety_only && item.safety_grade !== 'SAFE') return false;
      if (params.max_deposit && params.max_deposit > 0 && item.deposit_krw > params.max_deposit)
        return false;
      if (
        params.region &&
        !item.eupmyeondong.includes(params.region) &&
        !item.road_address.includes(params.region)
      ) {
        return false;
      }
      return true;
    });

    return {
      mode: 'listings',
      listings: filtered,
      total: filtered.length,
    };
  }
}

export interface RadiusParams {
  lat: number;
  lng: number;
  radius_m?: number;
  deal_type?: DealType | '';
  safety_only?: boolean;
}

export async function getRadiusListings(params: RadiusParams): Promise<RadiusResponse> {
  const radiusM = params.radius_m ?? 500;
  const qs = new URLSearchParams({
    lat: String(params.lat),
    lng: String(params.lng),
    radius_m: String(radiusM),
  });
  if (params.deal_type) qs.set('deal_type', params.deal_type);
  if (params.safety_only) qs.set('safety_only', 'true');

  try {
    return await fetchJsonWithTimeout<RadiusResponse>(
      `${API_BASE}/api/v1/listings/radius?${qs.toString()}`
    );
  } catch {
    const withDist = getAllOfflineListings()
      .map((item) => ({
        ...item,
        dist_m: Math.round(haversineDistanceMeters(params.lat, params.lng, item.lat, item.lng)),
      }))
      .filter((item) => {
        if (item.dist_m > radiusM) return false;
        if (params.deal_type && item.deal_type !== params.deal_type) return false;
        if (params.safety_only && item.safety_grade !== 'SAFE') return false;
        return true;
      })
      .sort((a, b) => a.dist_m - b.dist_m);

    return {
      total: withDist.length,
      center: { lat: params.lat, lng: params.lng },
      radius_m: radiusM,
      listings: withDist,
    };
  }
}

export async function getListingById(id: string): Promise<ListingDetailResponse> {
  try {
    return await fetchJsonWithTimeout<ListingDetailResponse>(`${API_BASE}/api/v1/listings/${id}`);
  } catch {
    const found =
      getAllOfflineListings().find((item) => item.id === id) ?? getAllOfflineListings()[0];
    return buildSeedListingDetail(found);
  }
}

export async function createListing(payload: CreateListingRequest): Promise<CreateListingResponse> {
  try {
    return await fetchJsonWithTimeout<CreateListingResponse>(`${API_BASE}/api/v1/listings`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  } catch (err) {
    if (err instanceof HttpError) {
      throw err;
    }
    const newId = `11111111-1111-4111-8111-${Date.now().toString().slice(-12).padStart(12, '0')}`;
    const newUnitId = `22222222-2222-4222-8222-${Date.now().toString().slice(-12).padStart(12, '0')}`;
    const created: ListingSummary = {
      id: newId,
      unit_id: newUnitId,
      pnu: payload.pnu,
      dong_ho: payload.dong_ho,
      building_name: payload.building_name || '신규 등록 단지',
      road_address: payload.road_address,
      eupmyeondong: payload.eupmyeondong || '복대동',
      lat: payload.lat ?? CHEONGJU_CENTER.lat,
      lng: payload.lng ?? CHEONGJU_CENTER.lng,
      source_type: payload.source_type,
      deal_type: payload.deal_type,
      deposit_krw: payload.deposit_krw,
      monthly_rent_krw: payload.monthly_rent_krw ?? 0,
      exclusive_area_sqm: payload.exclusive_area_sqm,
      floor: payload.floor ?? 5,
      safety_grade: 'SAFE',
      status: 'ACTIVE',
      title: payload.title,
    };
    offlineCreatedListings = [created, ...offlineCreatedListings];

    return {
      id: newId,
      unit_id: newUnitId,
      status: 'ACTIVE',
      safety_grade: 'SAFE',
      cache_hit: false,
      deduplication_group: `${payload.pnu}:${payload.dong_ho}`,
    };
  }
}

export async function updateListingStatus(
  id: string,
  payload: UpdateListingStatusRequest
): Promise<UpdateListingStatusResponse> {
  try {
    return await fetchJsonWithTimeout<UpdateListingStatusResponse>(
      `${API_BASE}/api/v1/listings/${id}/status`,
      {
        method: 'PATCH',
        body: JSON.stringify(payload),
      }
    );
  } catch (err) {
    if (err instanceof HttpError) {
      throw err;
    }
    offlineCreatedListings = offlineCreatedListings.map((item) =>
      item.id === id ? { ...item, status: payload.status } : item
    );
    return {
      id,
      status: payload.status,
      registry_unsubscribed: payload.status === 'SOLD' || payload.status === 'EXPIRED',
    };
  }
}

export function parseNLQueryOffline(query: string, userBudgetKrw = 0): NLSearchResponse {
  const q = query.trim();
  let region = '';
  let centerLat = CHEONGJU_CENTER.lat;
  let centerLng = CHEONGJU_CENTER.lng;

  if (q.includes('오창')) {
    region = '오창읍';
    centerLat = OCHANG_CENTER.lat;
    centerLng = OCHANG_CENTER.lng;
  } else if (q.includes('복대') || q.includes('지웰')) {
    region = '복대동';
    centerLat = 36.6396;
    centerLng = 127.4285;
  } else if (q.includes('가경')) {
    region = '가경동';
    centerLat = 36.6251;
    centerLng = 127.4342;
  } else if (q.includes('용암')) {
    region = '용암동';
    centerLat = 36.6122;
    centerLng = 127.5038;
  }

  let dealType: DealType | '' = '';
  if (q.includes('전세')) dealType = 'JEONSE';
  else if (q.includes('월세')) dealType = 'MONTHLY';
  else if (q.includes('매매')) dealType = 'SALE';

  let maxDeposit = userBudgetKrw > 0 ? userBudgetKrw : 0;
  const eokMatch = q.match(/(\d+(?:\.\d+)?)\s*억/);
  if (eokMatch) {
    maxDeposit = Math.round(parseFloat(eokMatch[1]) * 100_000_000);
  }

  const safetyOnly = q.includes('안전') || q.includes('보증') || q.includes('HUG');

  const results = getAllOfflineListings().filter((item) => {
    if (
      region &&
      !item.eupmyeondong.includes(region) &&
      !item.building_name.includes(region) &&
      !item.road_address.includes(region)
    ) {
      return false;
    }
    if (dealType && item.deal_type !== dealType) return false;
    if (maxDeposit > 0 && item.deposit_krw > maxDeposit) return false;
    if (safetyOnly && item.safety_grade !== 'SAFE') return false;
    return true;
  });

  return {
    parsed: {
      region,
      deal_type: dealType,
      max_deposit_krw: maxDeposit,
      safety_only: safetyOnly,
      center_lat: centerLat,
      center_lng: centerLng,
      engine: 'offline-heuristic-parser',
    },
    results,
  };
}

export async function searchNaturalLanguage(payload: NLSearchRequest): Promise<NLSearchResponse> {
  try {
    return await fetchJsonWithTimeout<NLSearchResponse>(`${API_BASE}/api/v1/search/nl`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  } catch {
    return parseNLQueryOffline(payload.query, payload.user_budget_krw ?? 0);
  }
}

export async function getSpatialLayer(
  layer: SpatialLayerId,
  bounds?: { sw_lat: number; sw_lng: number; ne_lat: number; ne_lng: number }
): Promise<GeoJSONFeatureCollection> {
  const qs = new URLSearchParams();
  if (bounds) {
    qs.set('sw_lat', String(bounds.sw_lat));
    qs.set('sw_lng', String(bounds.sw_lng));
    qs.set('ne_lat', String(bounds.ne_lat));
    qs.set('ne_lng', String(bounds.ne_lng));
  }
  const suffix = qs.toString() ? `?${qs.toString()}` : '';
  try {
    return await fetchJsonWithTimeout<GeoJSONFeatureCollection>(
      `${API_BASE}/api/v1/layers/${layer}${suffix}`
    );
  } catch {
    return buildSeedSpatialLayer(layer);
  }
}

export async function calculateLoanAndFee(
  payload: LoanFeeCalcRequest
): Promise<LoanFeeCalcResponse> {
  try {
    return await fetchJsonWithTimeout<LoanFeeCalcResponse>(
      `${API_BASE}/api/v1/tools/loan-fee-calc`,
      {
        method: 'POST',
        body: JSON.stringify(payload),
      }
    );
  } catch {
    const requiredLoan = Math.max(0, payload.deposit_krw - payload.equity_krw);
    const ltvPct =
      payload.deposit_krw > 0
        ? Math.round((requiredLoan / payload.deposit_krw) * 1000) / 10
        : 0;
    const safeRatePct = Number.isFinite(payload.annual_rate_pct)
      ? Math.max(0, payload.annual_rate_pct)
      : 0;
    const safeTermYears = Number.isFinite(payload.term_years)
      ? Math.max(1, payload.term_years)
      : 1;
    const monthlyRate = safeRatePct / 100 / 12;
    const totalMonths = Math.round(safeTermYears * 12);
    let monthlyPayment = 0;
    if (requiredLoan > 0) {
      if (monthlyRate === 0) {
        monthlyPayment = Math.round(requiredLoan / totalMonths);
      } else {
        const factor = Math.pow(1 + monthlyRate, totalMonths);
        monthlyPayment =
          factor > 1
            ? Math.round((requiredLoan * monthlyRate * factor) / (factor - 1))
            : Math.round(requiredLoan / totalMonths);
      }
    }
    const monthlyInterest = Math.round(requiredLoan * monthlyRate);
    const brokerageRatePct = payload.deal_type === 'SALE' ? 0.4 : 0.3;
    const txBase =
      payload.deal_type === 'MONTHLY'
        ? payload.deposit_krw + (payload.monthly_rent_krw ?? 0) * 100
        : payload.deposit_krw;
    const brokerageFee = Math.round((txBase * brokerageRatePct) / 100);

    return {
      required_loan_krw: requiredLoan,
      ltv_pct: ltvPct,
      monthly_payment_krw: monthlyPayment,
      monthly_interest_krw: monthlyInterest,
      brokerage_fee_krw: brokerageFee,
      brokerage_rate_pct: brokerageRatePct,
    };
  }
}

export async function estimateAVM(payload: AVMEstimateRequest): Promise<AVMEstimateResponse> {
  try {
    return await fetchJsonWithTimeout<AVMEstimateResponse>(`${AI_BASE}/api/v1/ai/avm/estimate`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  } catch {
    const base =
      payload.recent_trade_krw > 0
        ? payload.recent_trade_krw
        : Math.round(payload.official_price_krw * 1.32);
    const pyeong = Math.max(1, payload.exclusive_area_sqm / 3.305785);
    return {
      estimated_price_krw: base,
      confidence_low_krw: Math.round(base * 0.94),
      confidence_high_krw: Math.round(base * 1.06),
      hug_max_deposit_krw: Math.round(base * 0.8),
      price_per_pyeong_krw: Math.round(base / pyeong),
      model_version: 'cheongju-avm-offline-v1',
    };
  }
}

const PROHIBITED_TERMS = ['최고', '무조건', '100%', '대박', '확실', '완벽', '초특급', '절대'];

export async function generateB2BCopy(payload: B2BCopyRequest): Promise<B2BCopyResponse> {
  try {
    return await fetchJsonWithTimeout<B2BCopyResponse>(`${AI_BASE}/api/v1/ai/b2b/copy`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  } catch {
    const filteredTerms: string[] = [];
    let sanitizedTitle = payload.title;
    for (const term of PROHIBITED_TERMS) {
      if (sanitizedTitle.includes(term)) {
        filteredTerms.push(term);
        sanitizedTitle = sanitizedTitle.replaceAll(term, '').trim();
      }
    }
    const dealLabel =
      payload.deal_type === 'SALE' ? '매매' : payload.deal_type === 'JEONSE' ? '전세' : '월세';
    const featuresStr =
      payload.features.length > 0 ? payload.features.join(' · ') : '채광 양호 · 교통 편리';

    return {
      copy: `[공인중개사 확인 매물] ${sanitizedTitle || '추천 주거 매물'} (${dealLabel}, 전용 ${payload.area_sqm.toFixed(1)}㎡). 주요 특징: ${featuresStr}. 등기부등본 및 건축물대장 확인 완료.`,
      filtered_terms: filteredTerms,
    };
  }
}
