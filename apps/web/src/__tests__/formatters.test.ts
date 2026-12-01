import { describe, expect, it } from 'vitest';
import {
  formatArea,
  formatKRW,
  formatListingPrice,
  getMapEngineLabel,
  getSafetyGradeMeta,
  pyeongToSqm,
  sqmToPyeong,
} from '@/lib/formatters';

describe('formatters', () => {
  it('converts between sqm and pyeong accurately', () => {
    expect(sqmToPyeong(84.97)).toBeCloseTo(25.7, 1);
    expect(pyeongToSqm(25.7)).toBeCloseTo(84.96, 1);
    expect(sqmToPyeong(0)).toBe(0);
    expect(sqmToPyeong(-10)).toBe(0);
  });

  it('formats area according to unit', () => {
    expect(formatArea(84.97, 'pyeong')).toBe('25.7평');
    expect(formatArea(84.97, 'sqm')).toBe('85.0㎡');
    expect(formatArea(0, 'pyeong')).toBe('0평');
    expect(formatArea(0, 'sqm')).toBe('0㎡');
  });

  it('formats KRW in compact and full notation', () => {
    expect(formatKRW(620_000_000, true)).toBe('6.2억');
    expect(formatKRW(620_000_000, false)).toBe('6억 2,000만');
    expect(formatKRW(30_000_000, false)).toBe('3,000만');
    expect(formatKRW(0, false)).toBe('0원');
    expect(formatKRW(5_000, false)).toBe('5,000원');
    expect(formatKRW(5_000, true)).toBe('5,000원');
    expect(formatKRW(99_999_000, false)).toBe('1억');
    expect(formatKRW(199_999_000, false)).toBe('2억');
    expect(formatKRW(-5_000, false)).toBe('-5,000원');
    expect(formatKRW(-99_999_000, false)).toBe('-1억');
  });

  it('formats listing price for SALE, JEONSE, and MONTHLY', () => {
    expect(formatListingPrice('SALE', 620_000_000, 0, true)).toBe('매매 6.2억');
    expect(formatListingPrice('JEONSE', 270_000_000, 0, true)).toBe('전세 2.7억');
    expect(formatListingPrice('MONTHLY', 30_000_000, 850_000, true)).toBe(
      '월세 3,000만/85만'
    );
  });

  it('returns correct semantic colors for safety grades', () => {
    expect(getSafetyGradeMeta('SAFE').color).toBe('#16A34A');
    expect(getSafetyGradeMeta('CAUTION').color).toBe('#EAB308');
    expect(getSafetyGradeMeta('DANGER').color).toBe('#DC2626');
  });

  it('formats active map engine badge labels', () => {
    expect(getMapEngineLabel('maplibre', 'normal')).toBe('MapLibre · 일반');
    expect(getMapEngineLabel('naver', 'satellite')).toBe('네이버 · 위성');
    expect(getMapEngineLabel('kakao', 'normal')).toBe('카카오 · 일반');
    expect(getMapEngineLabel('google', 'satellite')).toBe('구글 · 위성');
  });
});
