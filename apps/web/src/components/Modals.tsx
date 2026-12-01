'use client';

import React, { useState } from 'react';
import {
  Building2,
  Check,
  Sparkles,
  Trash2,
  X,
} from 'lucide-react';
import {
  createListing,
  estimateAVM,
  generateB2BCopy,
  updateListingStatus,
} from '@/lib/api-client';
import {
  formatArea,
  formatKRW,
  formatListingPrice,
  getSafetyGradeMeta,
} from '@/lib/formatters';
import { useMapStore } from '@/stores/useMapStore';
import { useUIStore } from '@/stores/useUIStore';
import type {
  AVMEstimateResponse,
  DealType,
  ListingSummary,
  MarkerDensity,
  SourceType,
} from '@/types/api';

interface ModalsProps {
  listings: ListingSummary[];
  onListingsChanged: () => void;
}

export function Modals({ listings, onListingsChanged }: ModalsProps) {
  const {
    settingsModalOpen,
    setSettingsModalOpen,
    compareModalOpen,
    setCompareModalOpen,
    crmModalOpen,
    setCrmModalOpen,
    notificationsOpen,
    setNotificationsOpen,
    notifications,
    markAllNotificationsRead,
    budgetDrawerOpen,
    setBudgetDrawerOpen,
    userBudget,
    setUserBudget,
    areaUnit,
    setAreaUnit,
    compareIds,
    toggleCompare,
    role,
    showToast,
  } = useUIStore();

  const { markerDensity, setMarkerDensity, setSelectedListingId } = useMapStore();

  // B2B CRM State
  const [crmTab, setCrmTab] = useState<'create' | 'lifecycle'>('create');
  const [pnu, setPnu] = useState('4311425021108810099');
  const [dongHo, setDongHo] = useState('103동 1102호');
  const [buildingName, setBuildingName] = useState('오창 더샵 센트럴');
  const [roadAddress, setRoadAddress] = useState('충북 청주시 청원구 오창읍 과학산업2로 100');
  const [dealType, setDealType] = useState<DealType>('JEONSE');
  const [depositKrw, setDepositKrw] = useState(260_000_000);
  const [areaSqm, setAreaSqm] = useState(84.9);
  const [title, setTitle] = useState('오창 호수공원 뷰 남향 4베이 매물');
  const [description, setDescription] = useState('');
  const [filteredTerms, setFilteredTerms] = useState<string[]>([]);
  const [avmResult, setAvmResult] = useState<AVMEstimateResponse | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState<string | null>(null);

  const compareListings = listings.filter((l) => compareIds.includes(l.id));

  const handleGenerateCopy = async () => {
    const res = await generateB2BCopy({
      title,
      features: ['남향 4베이', '학세권', '즉시 입주'],
      deal_type: dealType,
      area_sqm: areaSqm,
      deposit_krw: depositKrw,
    });
    setDescription(res.copy);
    setFilteredTerms(res.filtered_terms);
  };

  const handleEstimateAvm = async () => {
    const res = await estimateAVM({
      region: '오창읍',
      exclusive_area_sqm: areaSqm,
      floor: 11,
      total_floors: 25,
      built_year: 2020,
      official_price_krw: Math.round(depositKrw * 0.8),
      recent_trade_krw: Math.round(depositKrw * 1.25),
    });
    setAvmResult(res);
  };

  const handleCreateListing = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitError(null);
    setSubmitting(true);
    try {
      const sourceType: SourceType = role === 'OWNER' ? 'C2C_OWNER' : 'B2B_AGENT';
      const created = await createListing({
        pnu,
        dong_ho: dongHo,
        building_name: buildingName,
        road_address: roadAddress,
        eupmyeondong: '오창읍',
        lat: 36.7138,
        lng: 127.4282,
        source_type: sourceType,
        deal_type: dealType,
        deposit_krw: depositKrw,
        exclusive_area_sqm: areaSqm,
        floor: 11,
        title,
        description,
      });
      showToast(`매물 등록 완료 (${created.safety_grade} 등급)`);
      onListingsChanged();
      setCrmModalOpen(false);
    } catch (err) {
      const message =
        err instanceof Error && err.message ? err.message : '매물 등록에 실패했습니다.';
      setSubmitError(`매물 등록 실패: ${message}`);
      showToast(`매물 등록 실패: ${message}`);
    } finally {
      setSubmitting(false);
    }
  };

  const handleStatusChange = async (
    id: string,
    status: 'ACTIVE' | 'RESERVED' | 'SOLD' | 'EXPIRED'
  ) => {
    try {
      const res = await updateListingStatus(id, { status });
      showToast(
        `상태 변경: ${res.status}${res.registry_unsubscribed ? ' (등기 감시 자동 해제)' : ''}`
      );
      onListingsChanged();
    } catch (err) {
      const message =
        err instanceof Error && err.message ? err.message : '상태 변경에 실패했습니다.';
      showToast(`상태 변경 실패: ${message}`);
    }
  };

  return (
    <>
      {/* Notification Popover */}
      {notificationsOpen && (
        <div
          className="fixed inset-0 z-app-hub"
          onClick={() => setNotificationsOpen(false)}
        >
          <div
            className="absolute top-[64px] right-3 w-[340px] max-w-[calc(100vw-24px)] rounded-modal bg-surface-panel border border-surface-border shadow-2xl p-4 space-y-3"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between">
              <h3 className="text-sm font-bold">알림함</h3>
              <button
                type="button"
                onClick={markAllNotificationsRead}
                className="text-xs font-semibold text-brand-primary hover:underline flex items-center gap-1"
              >
                <Check className="w-3.5 h-3.5" />
                모두 읽음
              </button>
            </div>
            <div className="space-y-2 max-h-80 overflow-y-auto">
              {notifications.map((n) => (
                <button
                  key={n.id}
                  type="button"
                  onClick={() => {
                    if (n.listingId) setSelectedListingId(n.listingId);
                    setNotificationsOpen(false);
                  }}
                  className={`w-full text-left p-2.5 rounded-card border transition-colors ${
                    n.read
                      ? 'bg-surface-panel border-surface-border'
                      : 'bg-brand-primary-soft border-blue-200'
                  }`}
                >
                  <div className="flex items-center justify-between text-xs mb-0.5">
                    <span className="font-bold text-surface-text-primary">{n.title}</span>
                    <span className="text-[11px] text-surface-text-muted">{n.timestamp}</span>
                  </div>
                  <p className="text-xs text-surface-text-secondary leading-snug">{n.body}</p>
                </button>
              ))}
            </div>
          </div>
        </div>
      )}

      {/* Personal Budget Drawer (z-1200) */}
      {budgetDrawerOpen && (
        <div
          className="fixed inset-0 z-right-drawer bg-slate-900/25"
          onClick={() => setBudgetDrawerOpen(false)}
        >
          <aside
            className="absolute top-[56px] right-0 bottom-0 w-[360px] max-w-full bg-surface-panel border-l border-surface-border shadow-2xl p-4 space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between">
              <h3 className="text-base font-bold">개인 가용 예산 설정</h3>
              <button
                type="button"
                onClick={() => setBudgetDrawerOpen(false)}
                aria-label="예산 드로어 닫기"
                className="p-1.5 rounded-md hover:bg-surface-panel-muted"
              >
                <X className="w-5 h-5" />
              </button>
            </div>
            <div className="space-y-3 text-xs">
              <label className="block">
                <span className="font-semibold text-surface-text-secondary block mb-1">
                  보유 자기자본 ({formatKRW(userBudget.equityKrw, false)})
                </span>
                <input
                  type="number"
                  step={10_000_000}
                  value={userBudget.equityKrw}
                  onChange={(e) =>
                    setUserBudget({
                      ...userBudget,
                      equityKrw: Number(e.target.value) || 0,
                    })
                  }
                  className="w-full h-10 px-3 rounded-input border border-surface-border tabular-nums font-bold"
                />
              </label>
              <label className="block">
                <span className="font-semibold text-surface-text-secondary block mb-1">
                  예상 대출 한도 ({formatKRW(userBudget.loanLimitKrw, false)})
                </span>
                <input
                  type="number"
                  step={10_000_000}
                  value={userBudget.loanLimitKrw}
                  onChange={(e) =>
                    setUserBudget({
                      ...userBudget,
                      loanLimitKrw: Number(e.target.value) || 0,
                    })
                  }
                  className="w-full h-10 px-3 rounded-input border border-surface-border tabular-nums font-bold"
                />
              </label>
              <div className="rounded-card bg-brand-primary-soft p-3 border border-blue-200">
                <p className="text-xs text-brand-primary font-semibold">총 가용 예산</p>
                <p className="text-lg font-bold text-surface-text-primary tabular-nums">
                  {formatKRW(userBudget.equityKrw + userBudget.loanLimitKrw, false)}
                </p>
              </div>
            </div>
          </aside>
        </div>
      )}

      {/* System Settings Modal (z-1400) */}
      {settingsModalOpen && (
        <div
          className="fixed inset-0 z-system-modal bg-slate-900/40 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setSettingsModalOpen(false)}
          role="dialog"
          aria-label="기본설정"
        >
          <div
            className="w-full max-w-md rounded-modal bg-surface-panel border border-surface-border shadow-2xl p-5 space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between">
              <h3 className="text-base font-bold">시스템 기본설정</h3>
              <button
                type="button"
                onClick={() => setSettingsModalOpen(false)}
                aria-label="기본설정 닫기"
                className="p-1.5 rounded-md hover:bg-surface-panel-muted"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            <div className="space-y-3">
              <div>
                <p className="text-xs font-semibold text-surface-text-secondary mb-1.5">
                  지도 마커 정보 밀도 (DRS 3단계)
                </p>
                <div className="grid grid-cols-3 gap-1.5">
                  {(
                    [
                      { id: 'price_area', label: '가격+면적' },
                      { id: 'price_only', label: '가격만' },
                      { id: 'color_pin', label: '컬러 핀' },
                    ] as { id: MarkerDensity; label: string }[]
                  ).map((opt) => (
                    <button
                      key={opt.id}
                      type="button"
                      onClick={() => setMarkerDensity(opt.id)}
                      className={`min-h-[40px] rounded-input text-xs font-bold border ${
                        markerDensity === opt.id
                          ? 'bg-brand-primary text-white border-brand-primary'
                          : 'bg-surface-panel-muted text-surface-text-primary border-surface-border'
                      }`}
                    >
                      {opt.label}
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <p className="text-xs font-semibold text-surface-text-secondary mb-1.5">
                  기본 면적 단위
                </p>
                <div className="grid grid-cols-2 gap-1.5">
                  <button
                    type="button"
                    onClick={() => setAreaUnit('pyeong')}
                    className={`min-h-[40px] rounded-input text-xs font-bold border ${
                      areaUnit === 'pyeong'
                        ? 'bg-brand-primary text-white border-brand-primary'
                        : 'bg-surface-panel-muted border-surface-border'
                    }`}
                  >
                    평 기준 (평)
                  </button>
                  <button
                    type="button"
                    onClick={() => setAreaUnit('sqm')}
                    className={`min-h-[40px] rounded-input text-xs font-bold border ${
                      areaUnit === 'sqm'
                        ? 'bg-brand-primary text-white border-brand-primary'
                        : 'bg-surface-panel-muted border-surface-border'
                    }`}
                  >
                    제곱미터 (㎡)
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Compare Modal (z-1400) */}
      {compareModalOpen && (
        <div
          className="fixed inset-0 z-system-modal bg-slate-900/40 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setCompareModalOpen(false)}
          role="dialog"
          aria-label="매물 비교함"
        >
          <div
            className="w-full max-w-2xl rounded-modal bg-surface-panel border border-surface-border shadow-2xl p-5 space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between">
              <h3 className="text-base font-bold">매물 비교함 ({compareListings.length}/3)</h3>
              <button
                type="button"
                onClick={() => setCompareModalOpen(false)}
                aria-label="비교함 닫기"
                className="p-1.5 rounded-md hover:bg-surface-panel-muted"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            {compareListings.length === 0 ? (
              <p className="text-sm text-surface-text-muted py-8 text-center">
                매물 카드 또는 상세 화면에서 &apos;비교함&apos; 버튼을 눌러 최대 3건까지 비교하세요.
              </p>
            ) : (
              <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                {compareListings.map((item) => {
                  const safetyMeta = getSafetyGradeMeta(item.safety_grade);
                  return (
                    <div
                      key={item.id}
                      className="rounded-card border border-surface-border p-3 space-y-2 bg-surface-panel-muted"
                    >
                      <div className="flex items-center justify-between">
                        <span
                          className="px-2 py-0.5 rounded-pill text-[11px] font-bold"
                          style={{
                            color: safetyMeta.color,
                            backgroundColor: safetyMeta.bgColor,
                          }}
                        >
                          {safetyMeta.shortLabel}
                        </span>
                        <button
                          type="button"
                          onClick={() => toggleCompare(item.id)}
                          aria-label="비교함에서 제거"
                          className="text-surface-text-muted hover:text-red-600"
                        >
                          <Trash2 className="w-4 h-4" />
                        </button>
                      </div>
                      <p className="text-sm font-bold truncate">{item.building_name}</p>
                      <p className="text-base font-bold text-brand-primary tabular-nums">
                        {formatListingPrice(
                          item.deal_type,
                          item.deposit_krw,
                          item.monthly_rent_krw,
                          true
                        )}
                      </p>
                      <p className="text-xs text-surface-text-secondary tabular-nums">
                        전용 {formatArea(item.exclusive_area_sqm, areaUnit)} · {item.floor}층
                      </p>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </div>
      )}

      {/* B2B Agent CRM & Listing Registration Modal (z-1400) */}
      {crmModalOpen && (
        <div
          className="fixed inset-0 z-system-modal bg-slate-900/45 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setCrmModalOpen(false)}
          role="dialog"
          aria-label="중개사 매물등록 및 CRM"
        >
          <div
            className="w-full max-w-xl max-h-[90vh] overflow-y-auto rounded-modal bg-surface-panel border border-surface-border shadow-2xl p-5 space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Building2 className="w-5 h-5 text-brand-primary" />
                <h3 className="text-base font-bold">B2B 매물 등록 · 공동중개 CRM</h3>
              </div>
              <button
                type="button"
                onClick={() => setCrmModalOpen(false)}
                aria-label="CRM 모달 닫기"
                className="p-1.5 rounded-md hover:bg-surface-panel-muted"
              >
                <X className="w-5 h-5" />
              </button>
            </div>

            <div className="flex gap-2 border-b border-surface-border pb-2">
              <button
                type="button"
                onClick={() => setCrmTab('create')}
                className={`px-3 py-1.5 rounded-input text-xs font-bold ${
                  crmTab === 'create'
                    ? 'bg-brand-primary text-white'
                    : 'bg-surface-panel-muted text-surface-text-secondary'
                }`}
              >
                신규 매물 등록
              </button>
              <button
                type="button"
                onClick={() => setCrmTab('lifecycle')}
                className={`px-3 py-1.5 rounded-input text-xs font-bold ${
                  crmTab === 'lifecycle'
                    ? 'bg-brand-primary text-white'
                    : 'bg-surface-panel-muted text-surface-text-secondary'
                }`}
              >
                공동중개 상태 관리 ({listings.length})
              </button>
            </div>

            {crmTab === 'create' ? (
              <form onSubmit={handleCreateListing} className="space-y-3 text-xs">
                <div className="grid grid-cols-2 gap-2.5">
                  <label className="block">
                    <span className="font-semibold text-surface-text-secondary block mb-1">
                      PNU (19자리)
                    </span>
                    <input
                      required
                      minLength={19}
                      maxLength={19}
                      value={pnu}
                      onChange={(e) => setPnu(e.target.value)}
                      className="w-full h-9 px-2.5 rounded-input border border-surface-border tabular-nums"
                    />
                  </label>
                  <label className="block">
                    <span className="font-semibold text-surface-text-secondary block mb-1">
                      동·호수
                    </span>
                    <input
                      required
                      value={dongHo}
                      onChange={(e) => setDongHo(e.target.value)}
                      className="w-full h-9 px-2.5 rounded-input border border-surface-border"
                    />
                  </label>
                </div>

                <div className="grid grid-cols-2 gap-2.5">
                  <label className="block">
                    <span className="font-semibold text-surface-text-secondary block mb-1">
                      단지명
                    </span>
                    <input
                      required
                      value={buildingName}
                      onChange={(e) => setBuildingName(e.target.value)}
                      className="w-full h-9 px-2.5 rounded-input border border-surface-border"
                    />
                  </label>
                  <label className="block">
                    <span className="font-semibold text-surface-text-secondary block mb-1">
                      거래유형
                    </span>
                    <select
                      value={dealType}
                      onChange={(e) => setDealType(e.target.value as DealType)}
                      className="w-full h-9 px-2.5 rounded-input border border-surface-border"
                    >
                      <option value="SALE">매매</option>
                      <option value="JEONSE">전세</option>
                      <option value="MONTHLY">월세</option>
                    </select>
                  </label>
                </div>

                <label className="block">
                  <span className="font-semibold text-surface-text-secondary block mb-1">
                    도로명 주소
                  </span>
                  <input
                    required
                    value={roadAddress}
                    onChange={(e) => setRoadAddress(e.target.value)}
                    className="w-full h-9 px-2.5 rounded-input border border-surface-border"
                  />
                </label>

                <div className="grid grid-cols-2 gap-2.5">
                  <label className="block">
                    <span className="font-semibold text-surface-text-secondary block mb-1">
                      매매가 / 보증금 (원)
                    </span>
                    <input
                      type="number"
                      required
                      value={depositKrw}
                      onChange={(e) => setDepositKrw(Number(e.target.value) || 0)}
                      className="w-full h-9 px-2.5 rounded-input border border-surface-border tabular-nums"
                    />
                  </label>
                  <label className="block">
                    <span className="font-semibold text-surface-text-secondary block mb-1">
                      전용면적 (㎡)
                    </span>
                    <input
                      type="number"
                      step={0.1}
                      required
                      value={areaSqm}
                      onChange={(e) => setAreaSqm(Number(e.target.value) || 1)}
                      className="w-full h-9 px-2.5 rounded-input border border-surface-border tabular-nums"
                    />
                  </label>
                </div>

                <label className="block">
                  <span className="font-semibold text-surface-text-secondary block mb-1">
                    매물 제목
                  </span>
                  <input
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    className="w-full h-9 px-2.5 rounded-input border border-surface-border"
                  />
                </label>

                <div className="flex items-center gap-2">
                  <button
                    type="button"
                    onClick={handleGenerateCopy}
                    className="min-h-[36px] px-3 rounded-input bg-brand-primary-soft text-brand-primary font-bold flex items-center gap-1"
                  >
                    <Sparkles className="w-3.5 h-3.5" />
                    AI 컴플라이언스 홍보문구 생성
                  </button>
                  <button
                    type="button"
                    onClick={handleEstimateAvm}
                    className="min-h-[36px] px-3 rounded-input border border-surface-border font-bold"
                  >
                    AI AVM 시세 추정
                  </button>
                </div>

                {avmResult && (
                  <div className="rounded-card bg-surface-panel-muted p-2.5 border border-surface-border tabular-nums">
                    AVM 추정가: <strong>{formatKRW(avmResult.estimated_price_krw, false)}</strong>{' '}
                    (평당 {formatKRW(avmResult.price_per_pyeong_krw, true)})
                  </div>
                )}

                {description && (
                  <div className="space-y-1">
                    <textarea
                      rows={3}
                      value={description}
                      onChange={(e) => setDescription(e.target.value)}
                      className="w-full p-2.5 rounded-input border border-surface-border"
                    />
                    {filteredTerms.length > 0 && (
                      <p className="text-[11px] text-amber-700">
                        금지어 자동 필터링됨: {filteredTerms.join(', ')}
                      </p>
                    )}
                  </div>
                )}

                {submitError && (
                  <div
                    role="alert"
                    className="rounded-input border border-red-200 bg-red-50 px-3 py-2 text-xs font-semibold text-red-700"
                  >
                    {submitError}
                  </div>
                )}

                <button
                  type="submit"
                  disabled={submitting}
                  className="w-full min-h-[44px] rounded-input bg-brand-primary hover:bg-brand-primary-hover text-white font-bold text-sm"
                >
                  {submitting ? '등록 중...' : '등기 검증 및 매물 등록'}
                </button>
              </form>
            ) : (
              <div className="space-y-2 max-h-80 overflow-y-auto">
                {listings.map((item) => (
                  <div
                    key={item.id}
                    className="rounded-card border border-surface-border p-3 flex items-center justify-between gap-2 text-xs"
                  >
                    <div className="min-w-0">
                      <p className="font-bold truncate">
                        {item.building_name} {item.dong_ho}
                      </p>
                      <p className="text-surface-text-muted tabular-nums">
                        현재 상태: <strong>{item.status}</strong>
                      </p>
                    </div>
                    <div className="flex items-center gap-1 shrink-0">
                      {(['ACTIVE', 'RESERVED', 'SOLD'] as const).map((st) => (
                        <button
                          key={st}
                          type="button"
                          onClick={() => handleStatusChange(item.id, st)}
                          className={`px-2 py-1 rounded-md border font-semibold ${
                            item.status === st
                              ? 'bg-brand-primary text-white border-brand-primary'
                              : 'bg-surface-panel-muted border-surface-border'
                          }`}
                        >
                          {st}
                        </button>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      )}
    </>
  );
}
