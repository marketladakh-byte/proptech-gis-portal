'use client';

import React, { useEffect } from 'react';
import {
  Building2,
  Compass,
  GitCompare,
  Home,
  RotateCcw,
  ShieldCheck,
  X,
} from 'lucide-react';
import { formatKRW } from '@/lib/formatters';
import { QUICK_REGIONS } from '@/lib/seed-data';
import { useFilterStore } from '@/stores/useFilterStore';
import { useMapStore } from '@/stores/useMapStore';
import { useUIStore } from '@/stores/useUIStore';
import type { ListingSummary } from '@/types/api';

interface AppHubPopoverProps {
  listings: ListingSummary[];
}

export function AppHubPopover({ listings }: AppHubPopoverProps) {
  const {
    appHubOpen,
    setAppHubOpen,
    areaUnit,
    toggleAreaUnit,
    setCrmModalOpen,
    setCompareModalOpen,
    compareIds,
  } = useUIStore();
  const { resetMap, setViewport } = useMapStore();
  const { safetyOnly, setSafetyOnly, resetFilters } = useFilterStore();

  useEffect(() => {
    if (!appHubOpen) return;
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setAppHubOpen(false);
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [appHubOpen, setAppHubOpen]);

  if (!appHubOpen) return null;

  const safeCount = listings.filter((l) => l.safety_grade === 'SAFE').length;
  const safeRatio = listings.length > 0 ? Math.round((safeCount / listings.length) * 100) : 0;
  const avgDeposit =
    listings.length > 0
      ? Math.round(listings.reduce((acc, l) => acc + l.deposit_krw, 0) / listings.length)
      : 0;

  const handleResetAll = () => {
    resetFilters();
    resetMap();
    setAppHubOpen(false);
  };

  return (
    <div
      data-testid="app-hub-popover"
      className="fixed inset-0 z-app-hub bg-slate-900/30 backdrop-blur-[2px]"
      onClick={() => setAppHubOpen(false)}
      role="dialog"
      aria-label="앱 허브 메뉴"
    >
      <div
        className="absolute top-[64px] left-3 w-[340px] max-w-[calc(100vw-24px)] rounded-modal bg-surface-panel border border-surface-border shadow-2xl p-4 space-y-4"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-2">
            <Home className="w-4 h-4 text-brand-primary" />
            <h2 className="text-sm font-bold text-surface-text-primary">
              청주·오창 GIS 앱 허브
            </h2>
          </div>
          <button
            type="button"
            onClick={() => setAppHubOpen(false)}
            aria-label="앱 허브 닫기"
            className="p-1.5 rounded-md hover:bg-surface-panel-muted text-surface-text-muted"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Real-time KPI Summary */}
        <div className="grid grid-cols-3 gap-2">
          <div className="rounded-card bg-surface-panel-muted p-2.5 border border-surface-border">
            <p className="text-[11px] text-surface-text-muted">탐색 매물</p>
            <p className="text-base font-bold text-surface-text-primary tabular-nums">
              {listings.length}건
            </p>
          </div>
          <div className="rounded-card bg-green-50 p-2.5 border border-green-200">
            <p className="text-[11px] text-green-700">안전 비율</p>
            <p className="text-base font-bold text-safety-safe tabular-nums">{safeRatio}%</p>
          </div>
          <div className="rounded-card bg-surface-panel-muted p-2.5 border border-surface-border">
            <p className="text-[11px] text-surface-text-muted">평균 보증금</p>
            <p className="text-sm font-bold text-surface-text-primary tabular-nums truncate">
              {formatKRW(avgDeposit, true)}
            </p>
          </div>
        </div>

        {/* Quick Region Jump */}
        <div>
          <p className="text-xs font-semibold text-surface-text-secondary mb-2 flex items-center gap-1">
            <Compass className="w-3.5 h-3.5 text-brand-primary" />
            권역 빠른 이동
          </p>
          <div className="grid grid-cols-2 gap-1.5">
            {QUICK_REGIONS.map((r) => (
              <button
                key={r.name}
                type="button"
                onClick={() => {
                  setViewport(r.lat, r.lng, r.zoom);
                  setAppHubOpen(false);
                }}
                className="min-h-[38px] px-2.5 rounded-input border border-surface-border bg-surface-panel-muted hover:bg-brand-primary-soft hover:border-brand-primary text-xs font-medium text-surface-text-primary text-left transition-colors"
              >
                {r.name}
              </button>
            ))}
          </div>
        </div>

        {/* One-touch Toggles & Tools */}
        <div className="space-y-1.5 pt-2 border-t border-surface-border">
          <button
            type="button"
            onClick={() => setSafetyOnly(!safetyOnly)}
            className="w-full min-h-[40px] px-3 rounded-input flex items-center justify-between bg-surface-panel-muted hover:bg-brand-primary-soft text-xs font-semibold"
          >
            <span className="flex items-center gap-2">
              <ShieldCheck className="w-4 h-4 text-safety-safe" />
              안전매물만 보기
            </span>
            <span className={safetyOnly ? 'text-safety-safe font-bold' : 'text-surface-text-muted'}>
              {safetyOnly ? 'ON' : 'OFF'}
            </span>
          </button>

          <button
            type="button"
            onClick={toggleAreaUnit}
            className="w-full min-h-[40px] px-3 rounded-input flex items-center justify-between bg-surface-panel-muted hover:bg-brand-primary-soft text-xs font-semibold"
          >
            <span>면적 표시 단위</span>
            <span className="text-brand-primary font-bold tabular-nums">
              {areaUnit === 'pyeong' ? '평' : '㎡'}
            </span>
          </button>

          <button
            type="button"
            onClick={() => {
              setAppHubOpen(false);
              setCompareModalOpen(true);
            }}
            className="w-full min-h-[40px] px-3 rounded-input flex items-center justify-between bg-surface-panel-muted hover:bg-brand-primary-soft text-xs font-semibold"
          >
            <span className="flex items-center gap-2">
              <GitCompare className="w-4 h-4 text-brand-primary" />
              매물 비교함 열기
            </span>
            <span className="tabular-nums text-brand-primary font-bold">{compareIds.length}/3</span>
          </button>

          <button
            type="button"
            onClick={() => {
              setAppHubOpen(false);
              setCrmModalOpen(true);
            }}
            className="w-full min-h-[40px] px-3 rounded-input flex items-center justify-between bg-surface-panel-muted hover:bg-brand-primary-soft text-xs font-semibold"
          >
            <span className="flex items-center gap-2">
              <Building2 className="w-4 h-4 text-brand-primary" />
              중개사 매물등록 / CRM
            </span>
            <span className="text-surface-text-muted">열기</span>
          </button>

          <button
            type="button"
            onClick={handleResetAll}
            className="w-full min-h-[40px] px-3 rounded-input flex items-center justify-center gap-1.5 border border-surface-border hover:bg-slate-100 text-xs font-semibold text-surface-text-secondary"
          >
            <RotateCcw className="w-3.5 h-3.5" />
            전체 지도·필터 초기화
          </button>
        </div>
      </div>
    </div>
  );
}
