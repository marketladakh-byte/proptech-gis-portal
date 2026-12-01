'use client';

import React from 'react';
import {
  ChevronLeft,
  ChevronRight,
  GitCompare,
  Heart,
  MapPin,
  SearchX,
  ShieldCheck,
} from 'lucide-react';
import {
  formatArea,
  formatListingPrice,
  getDealTypeColor,
  getDealTypeLabel,
  getSafetyGradeMeta,
} from '@/lib/formatters';
import { useFilterStore } from '@/stores/useFilterStore';
import { useMapStore } from '@/stores/useMapStore';
import { useUIStore } from '@/stores/useUIStore';
import type { DealType, ListingSummary } from '@/types/api';

interface LeftListingDrawerProps {
  listings: ListingSummary[];
  onClearRadius: () => void;
  onResetFilters: () => void;
}

const DEAL_CHIPS: { value: DealType | ''; label: string }[] = [
  { value: '', label: '전체' },
  { value: 'SALE', label: '매매' },
  { value: 'JEONSE', label: '전세' },
  { value: 'MONTHLY', label: '월세' },
];

export function LeftListingDrawer({
  listings,
  onClearRadius,
  onResetFilters,
}: LeftListingDrawerProps) {
  const {
    leftDrawerOpen,
    setLeftDrawerOpen,
    areaUnit,
    favorites,
    toggleFavorite,
    compareIds,
    toggleCompare,
    favoritesOnly,
    setFavoritesOnly,
  } = useUIStore();

  const { dealType, setDealType, safetyOnly, setSafetyOnly, parsedQuery } = useFilterStore();
  const {
    hoveredListingId,
    setHoveredListingId,
    selectedListingId,
    setSelectedListingId,
    radiusFilter,
  } = useMapStore();

  return (
    <>
      {/* Floating Expand Handle when Collapsed */}
      {!leftDrawerOpen && (
        <button
          type="button"
          onClick={() => setLeftDrawerOpen(true)}
          data-testid="expand-left-drawer-btn"
          aria-label="매물목록 펼치기"
          className="fixed top-[72px] left-3 z-left-drawer min-h-[44px] px-3.5 rounded-pill bg-surface-panel border border-surface-border shadow-lg flex items-center gap-1.5 text-xs font-bold text-surface-text-primary hover:bg-brand-primary-soft transition-colors tabular-nums"
        >
          <span>매물목록 ({listings.length}건)</span>
          <ChevronRight className="w-4 h-4 text-brand-primary" />
        </button>
      )}

      {/* Horizontal Slide-In/Out Drawer (380px) */}
      <aside
        aria-label="매물 목록 드로어"
        data-testid="left-listing-drawer"
        className={`fixed top-[56px] left-0 bottom-0 w-[380px] max-w-[calc(100vw-24px)] z-left-drawer bg-surface-panel border-r border-surface-border shadow-xl flex flex-col transition-transform duration-200 ease-out ${
          leftDrawerOpen ? 'translate-x-0' : '-translate-x-full'
        }`}
      >
        {/* Collapse Side Handle (◀) */}
        {leftDrawerOpen && (
          <button
            type="button"
            onClick={() => setLeftDrawerOpen(false)}
            data-testid="collapse-left-drawer-btn"
            aria-label="매물목록 접기"
            className="touch-target absolute -right-11 top-1/2 -translate-y-1/2 w-[44px] h-[44px] rounded-r-card bg-surface-panel border border-l-0 border-surface-border shadow-md flex items-center justify-center text-surface-text-secondary hover:text-brand-primary"
          >
            <ChevronLeft className="w-5 h-5" />
          </button>
        )}

        {/* Filter Header */}
        <div className="p-3 border-b border-surface-border space-y-2.5 bg-surface-panel">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-bold text-surface-text-primary tabular-nums">
              탐색 매물{' '}
              <span className="text-brand-primary">{listings.length}건</span>
            </h2>
            <button
              type="button"
              onClick={() => setSafetyOnly(!safetyOnly)}
              aria-pressed={safetyOnly}
              data-testid="safety-only-toggle"
              className={`min-h-[36px] px-2.5 rounded-pill text-xs font-bold flex items-center gap-1 border transition-colors ${
                safetyOnly
                  ? 'bg-green-50 border-safety-safe text-safety-safe'
                  : 'bg-surface-panel-muted border-surface-border text-surface-text-secondary hover:bg-slate-100'
              }`}
            >
              <ShieldCheck className="w-3.5 h-3.5" />
              안전매물만
            </button>
          </div>

          {/* Deal-Type Filter Chips */}
          <div className="flex items-center gap-1.5" role="group" aria-label="거래유형 필터">
            {DEAL_CHIPS.map((chip) => {
              const active = dealType === chip.value;
              return (
                <button
                  key={chip.label}
                  type="button"
                  onClick={() => setDealType(chip.value)}
                  aria-pressed={active}
                  className={`min-h-[44px] flex-1 px-2 rounded-pill text-xs font-bold border transition-colors ${
                    active
                      ? 'bg-brand-primary text-white border-brand-primary'
                      : 'bg-surface-panel-muted text-surface-text-secondary border-surface-border hover:bg-slate-100'
                  }`}
                >
                  {chip.label}
                </button>
              );
            })}
          </div>

          {/* Active Radius / NL / Favorites Indicator */}
          {(radiusFilter || parsedQuery || favoritesOnly) && (
            <div className="flex flex-wrap gap-1.5 pt-1">
              {radiusFilter && (
                <button
                  type="button"
                  onClick={onClearRadius}
                  className="px-2 py-1 rounded-pill bg-blue-50 border border-blue-200 text-[11px] font-semibold text-brand-primary flex items-center gap-1"
                >
                  <MapPin className="w-3 h-3" />
                  반경 {radiusFilter.radiusM}m 해제 ✕
                </button>
              )}
              {parsedQuery && (
                <span className="px-2 py-1 rounded-pill bg-slate-100 text-[11px] font-medium text-surface-text-secondary">
                  AI 필터: {parsedQuery.region || '전체'}
                </span>
              )}
              {favoritesOnly && (
                <button
                  type="button"
                  onClick={() => setFavoritesOnly(false)}
                  className="px-2 py-1 rounded-pill bg-red-50 border border-red-200 text-[11px] font-semibold text-red-600"
                >
                  관심매물만 해제 ✕
                </button>
              )}
            </div>
          )}
        </div>

        {/* Listing Cards or Empty State */}
        <div className="flex-1 overflow-y-auto p-3 space-y-2.5 bg-surface-canvas/50">
          {listings.length === 0 ? (
            <div
              data-testid="empty-listings-state"
              className="h-full min-h-[300px] flex flex-col items-center justify-center text-center p-6 bg-surface-panel rounded-drawer border border-dashed border-surface-border"
            >
              <div className="w-14 h-14 rounded-full bg-surface-panel-muted flex items-center justify-center mb-3">
                <SearchX className="w-7 h-7 text-surface-text-muted" />
              </div>
              <p className="text-sm font-bold text-surface-text-primary mb-1">
                조건에 맞는 매물이 없습니다
              </p>
              <p className="text-xs text-surface-text-muted mb-4">
                적용된 거래유형·안전매물 필터 또는 반경 조건을 완화해 보세요.
              </p>
              <div className="flex flex-wrap items-center justify-center gap-2">
                <button
                  type="button"
                  onClick={onResetFilters}
                  className="min-h-[44px] px-4 rounded-input bg-brand-primary hover:bg-brand-primary-hover text-white text-xs font-bold transition-colors"
                >
                  필터 초기화
                </button>
                <button
                  type="button"
                  onClick={onClearRadius}
                  className="min-h-[44px] px-4 rounded-input border border-surface-border bg-surface-panel hover:bg-surface-panel-muted text-xs font-bold text-surface-text-primary transition-colors"
                >
                  반경 필터 해제
                </button>
              </div>
            </div>
          ) : (
            listings.map((item) => {
              const safetyMeta = getSafetyGradeMeta(item.safety_grade);
              const isSelected = selectedListingId === item.id;
              const isHovered = hoveredListingId === item.id;
              const isFav = favorites.includes(item.id);
              const isCompare = compareIds.includes(item.id);

              return (
                <article
                  key={item.id}
                  data-testid={`listing-card-${item.id}`}
                  onMouseEnter={() => setHoveredListingId(item.id)}
                  onMouseLeave={() => setHoveredListingId(null)}
                  onClick={() => setSelectedListingId(item.id)}
                  className={`rounded-card bg-surface-panel p-3.5 border cursor-pointer transition-all ${
                    isSelected
                      ? 'border-brand-primary ring-2 ring-brand-primary/20 shadow-md'
                      : isHovered
                        ? 'border-slate-400 shadow-sm'
                        : 'border-surface-border hover:border-slate-300'
                  }`}
                >
                  <div className="flex items-start justify-between gap-2 mb-1.5">
                    <div className="flex items-center gap-1.5 flex-wrap">
                      <span
                        className="px-2 py-0.5 rounded-pill text-[11px] font-bold text-white"
                        style={{ backgroundColor: getDealTypeColor(item.deal_type) }}
                      >
                        {getDealTypeLabel(item.deal_type)}
                      </span>
                      <span
                        className="px-2 py-0.5 rounded-pill text-[11px] font-bold border"
                        style={{
                          color: safetyMeta.color,
                          backgroundColor: safetyMeta.bgColor,
                          borderColor: safetyMeta.borderColor,
                        }}
                      >
                        {safetyMeta.shortLabel}
                      </span>
                      <span className="text-[11px] text-surface-text-muted">
                        {item.source_type === 'B2B_AGENT' ? '중개' : '직거래'}
                      </span>
                    </div>

                    <div className="flex items-center gap-1">
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          toggleCompare(item.id);
                        }}
                        aria-label="비교함 담기"
                        className={`p-1.5 rounded-md transition-colors ${
                          isCompare
                            ? 'bg-brand-primary-soft text-brand-primary'
                            : 'text-surface-text-muted hover:bg-surface-panel-muted'
                        }`}
                      >
                        <GitCompare className="w-4 h-4" />
                      </button>
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          toggleFavorite(item.id);
                        }}
                        aria-label="관심매물 토글"
                        className="p-1.5 rounded-md text-surface-text-muted hover:bg-surface-panel-muted"
                      >
                        <Heart
                          className={`w-4 h-4 ${isFav ? 'fill-red-500 text-red-500' : ''}`}
                        />
                      </button>
                    </div>
                  </div>

                  <p className="text-[18px] font-bold tracking-tight text-surface-text-primary tabular-nums">
                    {formatListingPrice(
                      item.deal_type,
                      item.deposit_krw,
                      item.monthly_rent_krw,
                      false
                    )}
                  </p>

                  <p className="text-sm font-semibold text-surface-text-primary mt-0.5 truncate">
                    {item.building_name}{' '}
                    <span className="font-normal text-surface-text-secondary">
                      {item.dong_ho}
                    </span>
                  </p>

                  <p className="text-xs text-surface-text-muted mt-1 tabular-nums">
                    전용 {formatArea(item.exclusive_area_sqm, areaUnit)} · {item.floor}층 ·{' '}
                    {item.eupmyeondong}
                    {typeof item.dist_m === 'number' ? ` · ${item.dist_m}m` : ''}
                  </p>

                  {item.title && (
                    <p className="text-xs text-surface-text-secondary mt-1.5 truncate">
                      {item.title}
                    </p>
                  )}
                </article>
              );
            })
          )}
        </div>
      </aside>
    </>
  );
}
