export type DealType = 'SALE' | 'JEONSE' | 'MONTHLY';
export type SafetyGrade = 'SAFE' | 'CAUTION' | 'DANGER';
export type SourceType = 'B2B_AGENT' | 'C2C_OWNER';
export type ListingStatus =
  | 'VERIFYING'
  | 'ACTIVE'
  | 'RESERVED'
  | 'SOLD'
  | 'EXPIRED'
  | 'HIDDEN';

export type UserRole = 'BUYER' | 'OWNER' | 'AGENT';
export type MapEngine = 'maplibre' | 'naver' | 'kakao' | 'google';
export type MapViewType = 'normal' | 'satellite';
export type SpatialLayerId = 'cadastral' | 'price_h3' | 'school_districts' | 'poi';
export type AreaUnit = 'pyeong' | 'sqm';
export type MarkerDensity = 'price_area' | 'price_only' | 'color_pin';

export interface HealthResponse {
  status: string;
  db: string;
  redis: string;
}

export interface RegionCluster {
  sido: string;
  sigungu: string;
  eupmyeondong: string;
  listing_count: number;
  avg_deposit_krw: number;
  lat: number;
  lng: number;
}

export interface ListingSummary {
  id: string;
  unit_id: string;
  pnu: string;
  dong_ho: string;
  building_name: string;
  road_address: string;
  eupmyeondong: string;
  lat: number;
  lng: number;
  source_type: SourceType;
  deal_type: DealType;
  deposit_krw: number;
  monthly_rent_krw: number;
  exclusive_area_sqm: number;
  floor: number;
  safety_grade: SafetyGrade;
  status: ListingStatus;
  title?: string;
  dist_m?: number;
}

export interface ViewportResponse {
  mode: 'clusters' | 'listings';
  clusters?: RegionCluster[];
  listings?: ListingSummary[];
  total: number;
}

export interface RadiusResponse {
  total: number;
  center: {
    lat: number;
    lng: number;
  };
  radius_m: number;
  listings: ListingSummary[];
}

export interface SafetyReport {
  id: string;
  listing_id: string;
  total_senior_debt_krw: number;
  jeonse_ratio: number;
  owner_matched: boolean;
  has_seizure_or_trust: boolean;
  is_illegal_building: boolean;
  hug_eligible: boolean;
  hug_max_deposit_krw: number;
  safety_grade: SafetyGrade;
  summary_reason?: string;
  verified_at: string;
}

export interface RealTransaction {
  id: number;
  pnu: string;
  deal_type: DealType;
  exclusive_area_sqm: number;
  price_krw: number;
  contract_date: string;
}

export interface BuildingInfo {
  name?: string;
  built_year?: number;
  total_floors?: number;
  official_price_krw?: number;
  avm_estimated_price_krw?: number;
}

export interface ListingDetailResponse {
  listing: ListingSummary;
  building?: BuildingInfo;
  safety_report: SafetyReport;
  real_transactions: RealTransaction[];
}

export interface CreateListingRequest {
  pnu: string;
  dong_ho: string;
  road_address: string;
  building_name?: string;
  sido?: string;
  sigungu?: string;
  eupmyeondong?: string;
  lat?: number;
  lng?: number;
  source_type: SourceType;
  deal_type: DealType;
  deposit_krw: number;
  monthly_rent_krw?: number;
  exclusive_area_sqm: number;
  floor?: number;
  title?: string;
  description?: string;
  agency_license_no?: string;
  owner_name?: string;
}

export interface CreateListingResponse {
  id: string;
  unit_id: string;
  status: ListingStatus;
  safety_grade: SafetyGrade;
  cache_hit: boolean;
  deduplication_group: string;
}

export interface UpdateListingStatusRequest {
  status: 'ACTIVE' | 'RESERVED' | 'SOLD' | 'EXPIRED';
}

export interface UpdateListingStatusResponse {
  id: string;
  status: ListingStatus;
  registry_unsubscribed: boolean;
}

export interface NLSearchRequest {
  query: string;
  user_budget_krw?: number;
}

export interface NLParsedQuery {
  region: string;
  deal_type: DealType | '';
  max_deposit_krw: number;
  safety_only: boolean;
  center_lat: number;
  center_lng: number;
  engine: string;
}

export interface NLSearchResponse {
  parsed: NLParsedQuery;
  results: ListingSummary[];
}

export interface GeoJSONFeature {
  type: 'Feature';
  geometry: {
    type: string;
    coordinates: unknown;
  };
  properties: Record<string, unknown>;
}

export interface GeoJSONFeatureCollection {
  type: 'FeatureCollection';
  features: GeoJSONFeature[];
}

export interface LoanFeeCalcRequest {
  deal_type: DealType;
  deposit_krw: number;
  monthly_rent_krw?: number;
  equity_krw: number;
  annual_rate_pct: number;
  term_years: number;
}

export interface LoanFeeCalcResponse {
  required_loan_krw: number;
  ltv_pct: number;
  monthly_payment_krw: number;
  monthly_interest_krw: number;
  brokerage_fee_krw: number;
  brokerage_rate_pct: number;
}

export interface AVMEstimateRequest {
  region: string;
  exclusive_area_sqm: number;
  floor: number;
  total_floors: number;
  built_year: number;
  official_price_krw: number;
  recent_trade_krw: number;
}

export interface AVMEstimateResponse {
  estimated_price_krw: number;
  confidence_low_krw: number;
  confidence_high_krw: number;
  hug_max_deposit_krw: number;
  price_per_pyeong_krw: number;
  model_version: string;
}

export interface B2BCopyRequest {
  title: string;
  features: string[];
  deal_type: DealType;
  area_sqm: number;
  deposit_krw: number;
}

export interface B2BCopyResponse {
  copy: string;
  filtered_terms: string[];
}

export interface NotificationItem {
  id: string;
  title: string;
  body: string;
  timestamp: string;
  read: boolean;
  type: 'price' | 'safety' | 'match';
  listingId?: string;
}
