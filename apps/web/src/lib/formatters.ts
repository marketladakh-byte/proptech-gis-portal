import type { AreaUnit, DealType, MapEngine, MapViewType, SafetyGrade } from '@/types/api';

const PYEONG_DIVISOR = 3.305785;

/**
 * Convert square meters (㎡) to Korean Pyeong (평)
 */
export function sqmToPyeong(sqm: number): number {
  if (!Number.isFinite(sqm) || sqm <= 0) return 0;
  return sqm / PYEONG_DIVISOR;
}

/**
 * Convert Korean Pyeong (평) to square meters (㎡)
 */
export function pyeongToSqm(pyeong: number): number {
  if (!Number.isFinite(pyeong) || pyeong <= 0) return 0;
  return pyeong * PYEONG_DIVISOR;
}

/**
 * Format area according to active unit ('pyeong' or 'sqm')
 */
export function formatArea(sqm: number, unit: AreaUnit, decimals = 1): string {
  if (!Number.isFinite(sqm) || sqm <= 0) {
    return unit === 'pyeong' ? '0평' : '0㎡';
  }
  if (unit === 'pyeong') {
    const p = sqmToPyeong(sqm);
    return `${p % 1 === 0 ? p.toFixed(0) : p.toFixed(decimals)}평`;
  }
  return `${sqm % 1 === 0 ? sqm.toFixed(0) : sqm.toFixed(decimals)}㎡`;
}

/**
 * Format Korean Won amount into compact 억/만 representation (e.g., 6.2억, 3억 5,000만)
 */
export function formatKRW(krw: number, compact = false): string {
  if (!Number.isFinite(krw) || krw === 0) return '0원';
  if (Math.abs(krw) < 10_000) {
    return `${Math.round(krw).toLocaleString('ko-KR')}원`;
  }

  const sign = krw < 0 ? '-' : '';
  const absKrw = Math.abs(krw);
  const totalMan = Math.round(absKrw / 10_000);
  const eok = Math.floor(totalMan / 10_000);
  const man = totalMan % 10_000;

  if (compact) {
    if (eok > 0 && man > 0) {
      const decimal = Math.round((man / 10000) * 10) / 10;
      return decimal > 0 ? `${sign}${(eok + decimal).toFixed(1)}억` : `${sign}${eok}억`;
    }
    if (eok > 0) return `${sign}${eok}억`;
    return `${sign}${man.toLocaleString('ko-KR')}만`;
  }

  if (eok > 0 && man > 0) {
    return `${sign}${eok}억 ${man.toLocaleString('ko-KR')}만`;
  }
  if (eok > 0) {
    return `${sign}${eok}억`;
  }
  return `${sign}${man.toLocaleString('ko-KR')}만`;
}

/**
 * Format listing price label for cards and markers
 */
export function formatListingPrice(
  dealType: DealType,
  depositKrw: number,
  monthlyRentKrw: number,
  compact = true
): string {
  const dealLabel = getDealTypeLabel(dealType);
  if (dealType === 'MONTHLY') {
    return `${dealLabel} ${formatKRW(depositKrw, compact)}/${formatKRW(monthlyRentKrw, compact)}`;
  }
  return `${dealLabel} ${formatKRW(depositKrw, compact)}`;
}

export function getDealTypeLabel(dealType: DealType): string {
  switch (dealType) {
    case 'SALE':
      return '매매';
    case 'JEONSE':
      return '전세';
    case 'MONTHLY':
      return '월세';
  }
}

export function getDealTypeColor(dealType: DealType): string {
  switch (dealType) {
    case 'SALE':
      return '#1E40AF';
    case 'JEONSE':
      return '#0D9488';
    case 'MONTHLY':
      return '#D97706';
  }
}

export interface SafetyGradeMeta {
  grade: SafetyGrade;
  label: string;
  shortLabel: string;
  color: string;
  bgColor: string;
  borderColor: string;
  description: string;
}

export function getSafetyGradeMeta(grade: SafetyGrade): SafetyGradeMeta {
  switch (grade) {
    case 'SAFE':
      return {
        grade: 'SAFE',
        label: '안전 (등기·HUG 인증)',
        shortLabel: '안전',
        color: '#16A34A',
        bgColor: '#F0FDF4',
        borderColor: '#BBF7D0',
        description: '등기부 소유자 일치, 선순위 채권 적정, 보증보험 가입 가능',
      };
    case 'CAUTION':
      return {
        grade: 'CAUTION',
        label: '주의 (선순위 채권 확인)',
        shortLabel: '주의',
        color: '#EAB308',
        bgColor: '#FEFCE8',
        borderColor: '#FEF08A',
        description: '선순위 채권 비율이 다소 높아 등기부 확인이 필요합니다',
      };
    case 'DANGER':
      return {
        grade: 'DANGER',
        label: '위험 (전세사기·압류 경고)',
        shortLabel: '위험',
        color: '#DC2626',
        bgColor: '#FEF2F2',
        borderColor: '#FECACA',
        description: '압류/신탁 등기 또는 깡통전세 위험으로 거래 주의가 필요합니다',
      };
  }
}

export function getMapEngineLabel(engine: MapEngine, viewType: MapViewType): string {
  const engineName =
    engine === 'maplibre'
      ? 'MapLibre'
      : engine === 'naver'
        ? '네이버'
        : engine === 'kakao'
          ? '카카오'
          : '구글';
  const modeName = viewType === 'satellite' ? '위성' : '일반';
  return `${engineName} · ${modeName}`;
}
