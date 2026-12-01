import type {
  GeoJSONFeatureCollection,
  ListingDetailResponse,
  ListingSummary,
  NotificationItem,
  RegionCluster,
  SpatialLayerId,
} from '@/types/api';

export const CHEONGJU_CENTER = {
  lat: 36.6424,
  lng: 127.489,
  zoom: 13,
};

export const OCHANG_CENTER = {
  lat: 36.7127,
  lng: 127.4289,
  zoom: 14,
};

export const QUICK_REGIONS = [
  { name: '청주시 전체', lat: 36.6424, lng: 127.489, zoom: 12 },
  { name: '오창읍', lat: 36.7127, lng: 127.4289, zoom: 14 },
  { name: '복대동 (지웰)', lat: 36.6396, lng: 127.4285, zoom: 14 },
  { name: '가경동', lat: 36.6251, lng: 127.4342, zoom: 14 },
  { name: '용암동', lat: 36.6122, lng: 127.5038, zoom: 14 },
  { name: '오송읍', lat: 36.6203, lng: 127.3274, zoom: 14 },
] as const;

export const SEED_CLUSTERS: RegionCluster[] = [
  {
    sido: '충청북도',
    sigungu: '청주시 청원구',
    eupmyeondong: '오창읍',
    listing_count: 142,
    avg_deposit_krw: 280_000_000,
    lat: 36.7127,
    lng: 127.4289,
  },
  {
    sido: '충청북도',
    sigungu: '청주시 흥덕구',
    eupmyeondong: '복대동',
    listing_count: 198,
    avg_deposit_krw: 495_000_000,
    lat: 36.6396,
    lng: 127.4285,
  },
  {
    sido: '충청북도',
    sigungu: '청주시 흥덕구',
    eupmyeondong: '가경동',
    listing_count: 115,
    avg_deposit_krw: 360_000_000,
    lat: 36.6251,
    lng: 127.4342,
  },
  {
    sido: '충청북도',
    sigungu: '청주시 상당구',
    eupmyeondong: '용암동',
    listing_count: 89,
    avg_deposit_krw: 245_000_000,
    lat: 36.6122,
    lng: 127.5038,
  },
];

export const SEED_LISTINGS: ListingSummary[] = [
  {
    id: '11111111-1111-4111-8111-111111111101',
    unit_id: '22222222-2222-4222-8222-222222222201',
    pnu: '4311325021104520001',
    dong_ho: '104동 1202호',
    building_name: '신영지웰시티 1차',
    road_address: '충북 청주시 흥덕구 대농로 17',
    eupmyeondong: '복대동',
    lat: 36.6401,
    lng: 127.4282,
    source_type: 'B2B_AGENT',
    deal_type: 'SALE',
    deposit_krw: 620_000_000,
    monthly_rent_krw: 0,
    exclusive_area_sqm: 84.97,
    floor: 12,
    safety_grade: 'SAFE',
    status: 'ACTIVE',
    title: '남향 로열층 풀옵션 올수리 매매',
  },
  {
    id: '11111111-1111-4111-8111-111111111102',
    unit_id: '22222222-2222-4222-8222-222222222202',
    pnu: '4311425021108810002',
    dong_ho: '203동 804호',
    building_name: '오창 롯데캐슬 더하이스트',
    road_address: '충북 청주시 청원구 오창읍 양청송대길 10',
    eupmyeondong: '오창읍',
    lat: 36.7134,
    lng: 127.4295,
    source_type: 'B2B_AGENT',
    deal_type: 'JEONSE',
    deposit_krw: 270_000_000,
    monthly_rent_krw: 0,
    exclusive_area_sqm: 84.88,
    floor: 8,
    safety_grade: 'SAFE',
    status: 'ACTIVE',
    title: '오창 호수공원 도보 5분 HUG 보증보험 가능 전세',
  },
  {
    id: '11111111-1111-4111-8111-111111111103',
    unit_id: '22222222-2222-4222-8222-222222222203',
    pnu: '4311425021109120003',
    dong_ho: '101동 1501호',
    building_name: '오창 센토피아 롯데캐슬',
    road_address: '충북 청주시 청원구 오창읍 중심상업2로 48',
    eupmyeondong: '오창읍',
    lat: 36.7112,
    lng: 127.4268,
    source_type: 'C2C_OWNER',
    deal_type: 'JEONSE',
    deposit_krw: 230_000_000,
    monthly_rent_krw: 0,
    exclusive_area_sqm: 59.94,
    floor: 15,
    safety_grade: 'SAFE',
    status: 'ACTIVE',
    title: '집주인 직거래 · 등기부 클린 전세',
  },
  {
    id: '11111111-1111-4111-8111-111111111104',
    unit_id: '22222222-2222-4222-8222-222222222204',
    pnu: '4311311400105120004',
    dong_ho: '302동 503호',
    building_name: '가경 아이파크 5단지',
    road_address: '충북 청주시 흥덕구 서현북로 70',
    eupmyeondong: '가경동',
    lat: 36.6258,
    lng: 127.4335,
    source_type: 'B2B_AGENT',
    deal_type: 'SALE',
    deposit_krw: 485_000_000,
    monthly_rent_krw: 0,
    exclusive_area_sqm: 84.95,
    floor: 5,
    safety_grade: 'SAFE',
    status: 'ACTIVE',
    title: '초품아 단지 · 시스템에어컨 4대 포함',
  },
  {
    id: '11111111-1111-4111-8111-111111111105',
    unit_id: '22222222-2222-4222-8222-222222222205',
    pnu: '4311111200103320005',
    dong_ho: '108동 402호',
    building_name: '용암 호반베르디움',
    road_address: '충북 청주시 상당구 용암북로 125',
    eupmyeondong: '용암동',
    lat: 36.6131,
    lng: 127.5025,
    source_type: 'B2B_AGENT',
    deal_type: 'MONTHLY',
    deposit_krw: 30_000_000,
    monthly_rent_krw: 850_000,
    exclusive_area_sqm: 74.21,
    floor: 4,
    safety_grade: 'CAUTION',
    status: 'ACTIVE',
    title: '즉시 입주 가능 · 선순위 채권 일부 존재',
  },
  {
    id: '11111111-1111-4111-8111-111111111106',
    unit_id: '22222222-2222-4222-8222-222222222206',
    pnu: '4311425021109900006',
    dong_ho: '205동 301호',
    building_name: '오창 한신더휴',
    road_address: '충북 청주시 청원구 오창읍 각리1길 22',
    eupmyeondong: '오창읍',
    lat: 36.7155,
    lng: 127.4315,
    source_type: 'B2B_AGENT',
    deal_type: 'JEONSE',
    deposit_krw: 295_000_000,
    monthly_rent_krw: 0,
    exclusive_area_sqm: 84.5,
    floor: 3,
    safety_grade: 'DANGER',
    status: 'ACTIVE',
    title: '급전세 · 근저당 설정 과다 주의 매물',
  },
  {
    id: '11111111-1111-4111-8111-111111111107',
    unit_id: '22222222-2222-4222-8222-222222222207',
    pnu: '4311325021104550007',
    dong_ho: '102동 1903호',
    building_name: '두산위브 지웰시티 2차',
    road_address: '충북 청주시 흥덕구 직지대로 436',
    eupmyeondong: '복대동',
    lat: 36.6414,
    lng: 127.4309,
    source_type: 'B2B_AGENT',
    deal_type: 'MONTHLY',
    deposit_krw: 50_000_000,
    monthly_rent_krw: 1_250_000,
    exclusive_area_sqm: 84.91,
    floor: 19,
    safety_grade: 'SAFE',
    status: 'ACTIVE',
    title: '현대백화점 직결 고층 시티뷰 월세',
  },
  {
    id: '11111111-1111-4111-8111-111111111108',
    unit_id: '22222222-2222-4222-8222-222222222208',
    pnu: '4311210100102120008',
    dong_ho: '105동 1004호',
    building_name: '청주 센트럴 자이',
    road_address: '충북 청주시 서원구 사직대로 210',
    eupmyeondong: '사직동',
    lat: 36.6382,
    lng: 127.4792,
    source_type: 'B2B_AGENT',
    deal_type: 'SALE',
    deposit_krw: 540_000_000,
    monthly_rent_krw: 0,
    exclusive_area_sqm: 99.18,
    floor: 10,
    safety_grade: 'SAFE',
    status: 'ACTIVE',
    title: '중대형 30평대 후반 무융자 급매',
  },
];

export function buildSeedListingDetail(listing: ListingSummary): ListingDetailResponse {
  const isSafe = listing.safety_grade === 'SAFE';
  const isCaution = listing.safety_grade === 'CAUTION';
  const basePrice =
    listing.deal_type === 'SALE'
      ? listing.deposit_krw
      : Math.round(listing.deposit_krw * 1.45);

  return {
    listing,
    building: {
      name: listing.building_name,
      built_year: 2018,
      total_floors: 25,
      official_price_krw: Math.round(basePrice * 0.72),
      avm_estimated_price_krw: Math.round(basePrice * 1.03),
    },
    safety_report: {
      id: `sr-${listing.id}`,
      listing_id: listing.id,
      total_senior_debt_krw: isSafe ? 0 : isCaution ? 85_000_000 : 210_000_000,
      jeonse_ratio: isSafe ? 62.5 : isCaution ? 78.4 : 94.2,
      owner_matched: listing.safety_grade !== 'DANGER',
      has_seizure_or_trust: listing.safety_grade === 'DANGER',
      is_illegal_building: false,
      hug_eligible: isSafe,
      hug_max_deposit_krw: Math.round(basePrice * 0.8),
      safety_grade: listing.safety_grade,
      summary_reason: isSafe
        ? '등기부등본 소유자 일치, 선순위 근저당 0원, HUG 전세보증보험 가입 적격 판정'
        : isCaution
          ? '선순위 채권 비율 78.4% — 계약 전 근저당 말소 특약 권장'
          : '선순위 채권 및 압류 이력 감지 — 전세보증보험 가입 불가 위험',
      verified_at: '2026-12-01T09:00:00Z',
    },
    real_transactions: [
      {
        id: 1,
        pnu: listing.pnu,
        deal_type: listing.deal_type,
        exclusive_area_sqm: listing.exclusive_area_sqm,
        price_krw: Math.round(listing.deposit_krw * 0.94),
        contract_date: '2026-07-14',
      },
      {
        id: 2,
        pnu: listing.pnu,
        deal_type: listing.deal_type,
        exclusive_area_sqm: listing.exclusive_area_sqm,
        price_krw: Math.round(listing.deposit_krw * 0.97),
        contract_date: '2026-09-02',
      },
      {
        id: 3,
        pnu: listing.pnu,
        deal_type: listing.deal_type,
        exclusive_area_sqm: listing.exclusive_area_sqm,
        price_krw: Math.round(listing.deposit_krw * 1.01),
        contract_date: '2026-11-11',
      },
    ],
  };
}

export function buildSeedSpatialLayer(layer: SpatialLayerId): GeoJSONFeatureCollection {
  switch (layer) {
    case 'cadastral':
      return {
        type: 'FeatureCollection',
        features: [
          {
            type: 'Feature',
            geometry: {
              type: 'Polygon',
              coordinates: [
                [
                  [127.426, 36.638],
                  [127.432, 36.638],
                  [127.432, 36.642],
                  [127.426, 36.642],
                  [127.426, 36.638],
                ],
              ],
            },
            properties: { pnu: '4311325021104520001', jimok: '대', label: '복대동 지웰 지구' },
          },
          {
            type: 'Feature',
            geometry: {
              type: 'Polygon',
              coordinates: [
                [
                  [127.425, 36.71],
                  [127.433, 36.71],
                  [127.433, 36.716],
                  [127.425, 36.716],
                  [127.425, 36.71],
                ],
              ],
            },
            properties: { pnu: '4311425021108810002', jimok: '대', label: '오창 과학산단 주거지' },
          },
        ],
      };
    case 'price_h3':
      return {
        type: 'FeatureCollection',
        features: [
          {
            type: 'Feature',
            geometry: {
              type: 'Polygon',
              coordinates: [
                [
                  [127.427, 36.637],
                  [127.434, 36.639],
                  [127.434, 36.644],
                  [127.427, 36.646],
                  [127.42, 36.644],
                  [127.42, 36.639],
                  [127.427, 36.637],
                ],
              ],
            },
            properties: { h3_index: '8830e1d811fffff', avg_pyeong_krw: 18500000, level: 'high' },
          },
          {
            type: 'Feature',
            geometry: {
              type: 'Polygon',
              coordinates: [
                [
                  [127.485, 36.639],
                  [127.493, 36.641],
                  [127.493, 36.646],
                  [127.485, 36.648],
                  [127.478, 36.646],
                  [127.478, 36.641],
                  [127.485, 36.639],
                ],
              ],
            },
            properties: { h3_index: '8830e1d823fffff', avg_pyeong_krw: 13200000, level: 'medium' },
          },
        ],
      };
    case 'school_districts':
      return {
        type: 'FeatureCollection',
        features: [
          {
            type: 'Feature',
            geometry: {
              type: 'Polygon',
              coordinates: [
                [
                  [127.422, 36.635],
                  [127.438, 36.635],
                  [127.438, 36.646],
                  [127.422, 36.646],
                  [127.422, 36.635],
                ],
              ],
            },
            properties: { school_name: '솔밭초등학교 학군', tier: '1군' },
          },
          {
            type: 'Feature',
            geometry: {
              type: 'Polygon',
              coordinates: [
                [
                  [127.424, 36.709],
                  [127.436, 36.709],
                  [127.436, 36.718],
                  [127.424, 36.718],
                  [127.424, 36.709],
                ],
              ],
            },
            properties: { school_name: '양청초등학교 학군', tier: '우수' },
          },
        ],
      };
    case 'poi':
      return {
        type: 'FeatureCollection',
        features: [
          {
            type: 'Feature',
            geometry: { type: 'Point', coordinates: [127.429, 36.641] },
            properties: { name: '현대백화점 충청점', category: 'shopping' },
          },
          {
            type: 'Feature',
            geometry: { type: 'Point', coordinates: [127.429, 36.713] },
            properties: { name: '오창호수공원', category: 'park' },
          },
          {
            type: 'Feature',
            geometry: { type: 'Point', coordinates: [127.489, 36.642] },
            properties: { name: '청주시청', category: 'civic' },
          },
        ],
      };
  }
}

export const SEED_NOTIFICATIONS: NotificationItem[] = [
  {
    id: 'notif-1',
    title: '등기부 변동 실시간 감지',
    body: '오창 한신더휴 205동 301호 근저당 추가 설정으로 안전등급이 위험으로 변경되었습니다.',
    timestamp: '10분 전',
    read: false,
    type: 'safety',
    listingId: '11111111-1111-4111-8111-111111111106',
  },
  {
    id: 'notif-2',
    title: '관심 단지 실거래가 갱신',
    body: '신영지웰시티 1차 84㎡ 최근 실거래가가 6억 2,600만 원으로 등록되었습니다.',
    timestamp: '1시간 전',
    read: false,
    type: 'price',
    listingId: '11111111-1111-4111-8111-111111111101',
  },
  {
    id: 'notif-3',
    title: '맞춤 예산 안전 매물 추천',
    body: '오창읍 전세 3억 이하 HUG 가입 가능 매물 2건이 새로 등록되었습니다.',
    timestamp: '어제',
    read: true,
    type: 'match',
    listingId: '11111111-1111-4111-8111-111111111102',
  },
];
