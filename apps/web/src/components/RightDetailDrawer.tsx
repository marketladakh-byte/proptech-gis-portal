'use client';

import React, { useEffect, useState } from 'react';
import {
  AlertTriangle,
  CalendarCheck,
  CheckCircle2,
  GitCompare,
  Heart,
  ShieldAlert,
  TrendingUp,
  X,
} from 'lucide-react';
import { calculateLoanAndFee, getListingById } from '@/lib/api-client';
import {
  formatArea,
  formatKRW,
  formatListingPrice,
  getDealTypeColor,
  getDealTypeLabel,
  getSafetyGradeMeta,
} from '@/lib/formatters';
import { useMapStore } from '@/stores/useMapStore';
import { useUIStore } from '@/stores/useUIStore';
import type { ListingDetailResponse, ListingSummary, LoanFeeCalcResponse } from '@/types/api';

interface RightDetailDrawerProps {
  listings?: ListingSummary[];
}

export function RightDetailDrawer({ listings = [] }: RightDetailDrawerProps) {
  const { selectedListingId, setSelectedListingId } = useMapStore();
  const {
    areaUnit,
    favorites,
    toggleFavorite,
    compareIds,
    toggleCompare,
    userBudget,
    showToast,
  } = useUIStore();

  const [detail, setDetail] = useState<ListingDetailResponse | null>(null);
  const [loading, setLoading] = useState(false);

  // Loan & Fee simulator state
  const [equityKrw, setEquityKrw] = useState(userBudget.equityKrw);
  const [ratePct, setRatePct] = useState(3.8);
  const [termYears, setTermYears] = useState(30);
  const [loanResult, setLoanResult] = useState<LoanFeeCalcResponse | null>(null);

  // Close on ESC key
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && selectedListingId) {
        setSelectedListingId(null);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [selectedListingId, setSelectedListingId]);

  const summaryListing = selectedListingId
    ? listings.find((item) => item.id === selectedListingId) ?? null
    : null;

  useEffect(() => {
    if (summaryListing) {
      setEquityKrw(Math.min(userBudget.equityKrw, summaryListing.deposit_krw));
    }
  }, [selectedListingId, summaryListing, userBudget.equityKrw]);

  useEffect(() => {
    if (!selectedListingId) {
      setDetail(null);
      return;
    }
    let cancelled = false;
    setLoading(true);
    getListingById(selectedListingId)
      .then((res) => {
        if (!cancelled) {
          setDetail(res);
          setEquityKrw(Math.min(userBudget.equityKrw, res.listing.deposit_krw));
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [selectedListingId, userBudget.equityKrw]);

  const listing = detail?.listing ?? summaryListing;

  useEffect(() => {
    if (!listing) return;
    let cancelled = false;
    calculateLoanAndFee({
      deal_type: listing.deal_type,
      deposit_krw: listing.deposit_krw,
      monthly_rent_krw: listing.monthly_rent_krw,
      equity_krw: equityKrw,
      annual_rate_pct: ratePct,
      term_years: termYears,
    }).then((res) => {
      if (!cancelled) setLoanResult(res);
    });
    return () => {
      cancelled = true;
    };
  }, [listing, equityKrw, ratePct, termYears]);

  if (!selectedListingId) return null;

  const safety = detail?.safety_report;
  const safetyMeta = safety ? getSafetyGradeMeta(safety.safety_grade) : null;
  const txs = detail?.real_transactions ?? [];
  const maxTxPrice = Math.max(...txs.map((t) => t.price_krw), 1);

  return (
    <aside
      aria-label="매물 상세 드로어"
      data-testid="right-detail-drawer"
      className="fixed top-[56px] right-0 bottom-0 w-[440px] max-w-full z-right-drawer bg-surface-panel border-l border-surface-border shadow-2xl flex flex-col"
    >
      {/* Header */}
      <div className="px-4 py-3 border-b border-surface-border flex items-center justify-between bg-surface-panel">
        <div className="min-w-0">
          <h2 className="text-base font-bold text-surface-text-primary truncate">
            {listing ? `${listing.building_name} ${listing.dong_ho}` : '매물 상세 불러오는 중...'}
          </h2>
          {listing && (
            <p className="text-xs text-surface-text-muted truncate">{listing.road_address}</p>
          )}
        </div>
        <button
          type="button"
          onClick={() => setSelectedListingId(null)}
          aria-label="상세 드로어 닫기"
          data-testid="close-right-drawer-btn"
          className="touch-target flex items-center justify-center rounded-input hover:bg-surface-panel-muted text-surface-text-secondary"
        >
          <X className="w-5 h-5" />
        </button>
      </div>

      {/* Body */}
      <div className="flex-1 overflow-y-auto p-4 space-y-5">
        {/* Gallery Banner */}
        {listing ? (
          <div className="relative h-36 rounded-drawer bg-gradient-to-br from-slate-800 via-slate-700 to-blue-900 p-4 flex flex-col justify-between text-white overflow-hidden">
            <div className="flex items-center justify-between">
              <span
                className="px-2.5 py-1 rounded-pill text-xs font-bold"
                style={{ backgroundColor: getDealTypeColor(listing.deal_type) }}
              >
                {getDealTypeLabel(listing.deal_type)}
              </span>
              <span className="px-2.5 py-1 rounded-pill bg-white/15 backdrop-blur-sm text-xs font-semibold tabular-nums">
                {listing.floor}층 · 전용 {formatArea(listing.exclusive_area_sqm, areaUnit)}
              </span>
            </div>
            <div>
              <p className="text-[20px] font-bold tracking-tight tabular-nums">
                {formatListingPrice(
                  listing.deal_type,
                  listing.deposit_krw,
                  listing.monthly_rent_krw,
                  false
                )}
              </p>
              {detail?.building?.avm_estimated_price_krw && (
                <p className="text-xs text-slate-200 tabular-nums">
                  AI AVM 추정 시세: {formatKRW(detail.building.avm_estimated_price_krw, false)}
                </p>
              )}
            </div>
          </div>
        ) : (
          <div className="h-36 rounded-drawer bg-slate-200 animate-pulse" />
        )}

        {loading || !safety || !safetyMeta ? (
          <div className="space-y-3 animate-pulse">
            <div className="h-24 rounded-card bg-slate-200" />
            <div className="h-32 rounded-card bg-slate-200" />
          </div>
        ) : (
          <>

            {/* Safety Traffic Light */}
            <section
              aria-label="권리분석 안전 신호등"
              data-testid="safety-traffic-light"
              className="rounded-card p-3.5 border"
              style={{
                backgroundColor: safetyMeta.bgColor,
                borderColor: safetyMeta.borderColor,
              }}
            >
              <div className="flex items-center justify-between mb-2">
                <div className="flex items-center gap-2">
                  {safety.safety_grade === 'SAFE' ? (
                    <CheckCircle2 className="w-5 h-5" style={{ color: safetyMeta.color }} />
                  ) : safety.safety_grade === 'CAUTION' ? (
                    <AlertTriangle className="w-5 h-5" style={{ color: safetyMeta.color }} />
                  ) : (
                    <ShieldAlert className="w-5 h-5" style={{ color: safetyMeta.color }} />
                  )}
                  <span className="text-sm font-bold" style={{ color: safetyMeta.color }}>
                    {safetyMeta.label}
                  </span>
                </div>
                <span className="text-xs font-bold tabular-nums text-surface-text-primary">
                  위험비율 {safety.jeonse_ratio.toFixed(1)}%
                </span>
              </div>
              <p className="text-xs text-surface-text-secondary mb-2.5">
                {safety.summary_reason || safetyMeta.description}
              </p>
              <div className="grid grid-cols-2 gap-2 text-xs">
                <div className="rounded-md bg-white/80 px-2.5 py-1.5">
                  <span className="text-surface-text-muted block">선순위 채권</span>
                  <span className="font-bold tabular-nums text-surface-text-primary">
                    {formatKRW(safety.total_senior_debt_krw, false)}
                  </span>
                </div>
                <div className="rounded-md bg-white/80 px-2.5 py-1.5">
                  <span className="text-surface-text-muted block">HUG 보증한도</span>
                  <span className="font-bold tabular-nums text-surface-text-primary">
                    {safety.hug_eligible
                      ? formatKRW(safety.hug_max_deposit_krw, false)
                      : '가입 제한'}
                  </span>
                </div>
              </div>
            </section>

            {/* Real-Transaction Trend Chart */}
            <section className="rounded-card border border-surface-border p-3.5 bg-surface-panel">
              <div className="flex items-center justify-between mb-3">
                <h3 className="text-sm font-bold text-surface-text-primary flex items-center gap-1.5">
                  <TrendingUp className="w-4 h-4 text-brand-primary" />
                  최근 실거래가 추이
                </h3>
                <span className="text-xs text-surface-text-muted tabular-nums">
                  {txs.length}건 기준
                </span>
              </div>
              <div className="space-y-2">
                {txs.map((tx) => {
                  const pct = Math.max(15, Math.round((tx.price_krw / maxTxPrice) * 100));
                  return (
                    <div key={tx.id} className="space-y-1">
                      <div className="flex items-center justify-between text-xs tabular-nums">
                        <span className="text-surface-text-muted">{tx.contract_date}</span>
                        <span className="font-bold text-surface-text-primary">
                          {formatKRW(tx.price_krw, false)}
                        </span>
                      </div>
                      <div className="h-2 rounded-pill bg-surface-panel-muted overflow-hidden">
                        <div
                          className="h-full rounded-pill bg-brand-primary transition-all"
                          style={{ width: `${pct}%` }}
                        />
                      </div>
                    </div>
                  );
                })}
              </div>
            </section>

          </>
        )}

        {/* Interactive Loan & Brokerage Fee Simulator */}
        <section className="rounded-card border border-surface-border p-3.5 bg-surface-panel-muted space-y-3">
          <h3 className="text-sm font-bold text-surface-text-primary">
            대출 · 중개보수 시뮬레이터
          </h3>

          <div className="space-y-2 text-xs">
            <div>
              <div className="flex justify-between mb-1">
                <span className="text-surface-text-secondary">자기자본</span>
                <span className="font-bold tabular-nums text-surface-text-primary">
                  {formatKRW(equityKrw, false)}
                </span>
              </div>
              <input
                type="range"
                min={0}
                max={listing?.deposit_krw ?? 500_000_000}
                step={5_000_000}
                value={equityKrw}
                onChange={(e) => setEquityKrw(Number(e.target.value))}
                aria-label="자기자본 슬라이더"
                className="w-full accent-brand-primary"
              />
            </div>

                <div className="grid grid-cols-2 gap-2">
                  <label className="block">
                    <span className="text-surface-text-secondary block mb-1">연 금리 (%)</span>
                    <input
                      type="number"
                      step={0.1}
                      min={1}
                      max={12}
                      value={ratePct}
                      onChange={(e) => setRatePct(Number(e.target.value) || 0)}
                      className="w-full h-9 px-2.5 rounded-input border border-surface-border bg-white tabular-nums font-semibold"
                    />
                  </label>
                  <label className="block">
                    <span className="text-surface-text-secondary block mb-1">대출 기간 (년)</span>
                    <input
                      type="number"
                      min={1}
                      max={50}
                      value={termYears}
                      onChange={(e) => setTermYears(Number(e.target.value) || 1)}
                      className="w-full h-9 px-2.5 rounded-input border border-surface-border bg-white tabular-nums font-semibold"
                    />
                  </label>
                </div>
              </div>

              {loanResult && (
                <div className="grid grid-cols-2 gap-2 pt-2 border-t border-surface-border text-xs">
                  <div className="rounded-md bg-white p-2 border border-surface-border">
                    <span className="text-surface-text-muted block">필요 대출금 (LTV)</span>
                    <span className="font-bold tabular-nums text-surface-text-primary">
                      {formatKRW(loanResult.required_loan_krw, true)} ({loanResult.ltv_pct}%)
                    </span>
                  </div>
                  <div className="rounded-md bg-white p-2 border border-surface-border">
                    <span className="text-surface-text-muted block">월 상환액</span>
                    <span className="font-bold tabular-nums text-brand-primary">
                      {loanResult.monthly_payment_krw.toLocaleString('ko-KR')}원
                    </span>
                  </div>
                  <div className="col-span-2 rounded-md bg-white p-2 border border-surface-border flex items-center justify-between">
                    <span className="text-surface-text-muted">
                      법정 중개보수 상한 ({loanResult.brokerage_rate_pct}%)
                    </span>
                    <span className="font-bold tabular-nums text-surface-text-primary">
                      {loanResult.brokerage_fee_krw.toLocaleString('ko-KR')}원
                    </span>
                  </div>
                </div>
              )}
        </section>
      </div>

      {/* Bottom Sticky Action Bar */}
      {listing && (
        <div className="p-3 border-t border-surface-border bg-surface-panel flex items-center gap-2">
          <button
            type="button"
            onClick={() => toggleFavorite(listing.id)}
            aria-label="관심매물 저장"
            className="touch-target px-3 rounded-input border border-surface-border hover:bg-surface-panel-muted flex items-center justify-center"
          >
            <Heart
              className={`w-5 h-5 ${
                favorites.includes(listing.id)
                  ? 'fill-red-500 text-red-500'
                  : 'text-surface-text-secondary'
              }`}
            />
          </button>
          <button
            type="button"
            onClick={() => toggleCompare(listing.id)}
            className={`min-h-[44px] px-3 rounded-input border text-xs font-bold flex items-center gap-1.5 ${
              compareIds.includes(listing.id)
                ? 'border-brand-primary bg-brand-primary-soft text-brand-primary'
                : 'border-surface-border bg-surface-panel text-surface-text-primary hover:bg-surface-panel-muted'
            }`}
          >
            <GitCompare className="w-4 h-4" />
            비교함
          </button>
          <button
            type="button"
            onClick={() =>
              showToast(`${listing.building_name} ${listing.dong_ho} 임장 예약이 접수되었습니다`)
            }
            className="min-h-[44px] flex-1 rounded-input bg-brand-primary hover:bg-brand-primary-hover text-white text-sm font-bold flex items-center justify-center gap-1.5 transition-colors"
          >
            <CalendarCheck className="w-4 h-4" />
            임장 예약하기
          </button>
        </div>
      )}
    </aside>
  );
}
