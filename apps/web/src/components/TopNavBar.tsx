'use client';

import React, { useEffect, useState } from 'react';
import {
  Bell,
  Building2,
  Heart,
  LayoutGrid,
  Search,
  Settings,
  User,
  X,
} from 'lucide-react';
import { getMapEngineLabel } from '@/lib/formatters';
import { useFilterStore } from '@/stores/useFilterStore';
import { useMapStore } from '@/stores/useMapStore';
import { useUIStore } from '@/stores/useUIStore';
import type { UserRole } from '@/types/api';

interface TopNavBarProps {
  onSearchSubmit: (query: string) => void;
}

const ROLE_LABELS: Record<UserRole, string> = {
  BUYER: '실수요·투자자',
  OWNER: '임대·매도인',
  AGENT: '공인중개사',
};

export function TopNavBar({ onSearchSubmit }: TopNavBarProps) {
  const { engine, mapType } = useMapStore();
  const { nlQuery, setNlQuery } = useFilterStore();
  const {
    areaUnit,
    toggleAreaUnit,
    favorites,
    favoritesOnly,
    setFavoritesOnly,
    notifications,
    notificationsOpen,
    setNotificationsOpen,
    appHubOpen,
    setAppHubOpen,
    setSettingsModalOpen,
    setBudgetDrawerOpen,
    setCrmModalOpen,
    role,
    setRole,
  } = useUIStore();

  const [inputVal, setInputVal] = useState(nlQuery);
  const unreadCount = notifications.filter((n) => !n.read).length;

  useEffect(() => {
    setInputVal(nlQuery);
  }, [nlQuery]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setNlQuery(inputVal);
    onSearchSubmit(inputVal);
  };

  const handleClearSearch = () => {
    setInputVal('');
    setNlQuery('');
    onSearchSubmit('');
  };

  return (
    <header
      className="fixed top-0 left-0 right-0 h-[56px] z-top-header bg-surface-panel border-b border-surface-border shadow-sm px-3 flex items-center justify-between gap-2"
      role="banner"
    >
      {/* Left Zone: App Launcher + Settings + Area Unit Toggle + Active Map Engine Badge */}
      <div className="flex items-center gap-1.5 shrink-0">
        <button
          id="app-launcher-btn"
          type="button"
          onClick={() => setAppHubOpen(!appHubOpen)}
          className="touch-target flex items-center justify-center rounded-input hover:bg-surface-panel-muted text-surface-text-primary transition-colors"
          aria-label="런처 메뉴 열기"
          aria-expanded={appHubOpen}
        >
          <LayoutGrid className="w-5 h-5 text-brand-primary" />
        </button>

        <button
          type="button"
          onClick={() => setSettingsModalOpen(true)}
          className="touch-target flex items-center justify-center rounded-input hover:bg-surface-panel-muted text-surface-text-secondary transition-colors"
          aria-label="기본설정"
          title="기본설정"
        >
          <Settings className="w-5 h-5" />
        </button>

        <button
          type="button"
          onClick={toggleAreaUnit}
          data-testid="area-unit-toggle"
          className="min-h-[44px] px-3 rounded-pill border border-surface-border bg-surface-panel-muted hover:bg-brand-primary-soft text-xs font-semibold text-surface-text-primary tabular-nums transition-colors"
          aria-label="면적 단위 전환"
        >
          {areaUnit === 'pyeong' ? '평 기준' : '㎡ 기준'}
        </button>

        <span
          data-testid="active-map-badge"
          className="hidden md:inline-flex items-center px-2.5 py-1 rounded-pill bg-brand-primary-soft text-brand-primary text-xs font-bold tabular-nums"
        >
          {getMapEngineLabel(engine, mapType)}
        </span>
      </div>

      {/* Center Zone: Integrated & AI Natural Language Search Bar */}
      <form
        onSubmit={handleSubmit}
        className="flex-1 max-w-xl mx-2 relative flex items-center"
        role="search"
      >
        <Search className="w-4 h-4 text-surface-text-muted absolute left-3 pointer-events-none" />
        <input
          type="text"
          value={inputVal}
          onChange={(e) => setInputVal(e.target.value)}
          placeholder="지역·단지명 또는 AI 자연어 검색 (예: 오창읍 전세 3억 이하)"
          aria-label="통합 및 AI 자연어 검색"
          className="w-full h-[40px] pl-9 pr-20 rounded-input border border-surface-border bg-surface-panel-muted text-sm text-surface-text-primary placeholder:text-surface-text-muted focus:outline-none focus:border-brand-primary focus:bg-white transition-colors"
        />
        {inputVal && (
          <button
            type="button"
            onClick={handleClearSearch}
            aria-label="검색어 지우기"
            className="absolute right-14 p-1.5 text-surface-text-muted hover:text-surface-text-primary"
          >
            <X className="w-4 h-4" />
          </button>
        )}
        <button
          type="submit"
          className="absolute right-1.5 px-2.5 py-1.5 rounded-md bg-brand-primary hover:bg-brand-primary-hover text-white text-xs font-semibold transition-colors"
        >
          AI 검색
        </button>
      </form>

      {/* Right Zone: Favorites + Notifications + Budget + Role Switcher */}
      <div className="flex items-center gap-1 shrink-0">
        <button
          type="button"
          onClick={() => setFavoritesOnly(!favoritesOnly)}
          aria-label="관심매물 필터"
          aria-pressed={favoritesOnly}
          className={`touch-target relative flex items-center justify-center rounded-input transition-colors ${
            favoritesOnly
              ? 'bg-red-50 text-red-600'
              : 'hover:bg-surface-panel-muted text-surface-text-secondary'
          }`}
        >
          <Heart className={`w-5 h-5 ${favoritesOnly ? 'fill-red-500 text-red-500' : ''}`} />
          {favorites.length > 0 && (
            <span className="absolute top-1.5 right-1 min-w-[16px] h-4 px-1 rounded-pill bg-red-500 text-white text-[10px] font-bold flex items-center justify-center tabular-nums">
              {favorites.length}
            </span>
          )}
        </button>

        <button
          type="button"
          onClick={() => setNotificationsOpen(!notificationsOpen)}
          aria-label="알림함"
          aria-expanded={notificationsOpen}
          className="touch-target relative flex items-center justify-center rounded-input hover:bg-surface-panel-muted text-surface-text-secondary transition-colors"
        >
          <Bell className="w-5 h-5" />
          {unreadCount > 0 && (
            <span className="absolute top-1.5 right-1 min-w-[16px] h-4 px-1 rounded-pill bg-brand-primary text-white text-[10px] font-bold flex items-center justify-center tabular-nums">
              {unreadCount}
            </span>
          )}
        </button>

        <button
          type="button"
          onClick={() => setBudgetDrawerOpen(true)}
          aria-label="개인설정 및 가용 예산"
          className="touch-target hidden sm:flex items-center justify-center rounded-input hover:bg-surface-panel-muted text-surface-text-secondary transition-colors"
          title="가용 예산 설정"
        >
          <User className="w-5 h-5" />
        </button>

        <select
          value={role}
          onChange={(e) => setRole(e.target.value as UserRole)}
          aria-label="역할 전환"
          className="h-[38px] px-2.5 rounded-input border border-surface-border bg-surface-panel-muted text-xs font-semibold text-surface-text-primary focus:outline-none focus:border-brand-primary"
        >
          {(Object.keys(ROLE_LABELS) as UserRole[]).map((r) => (
            <option key={r} value={r}>
              {ROLE_LABELS[r]}
            </option>
          ))}
        </select>

        {(role === 'AGENT' || role === 'OWNER') && (
          <button
            type="button"
            onClick={() => setCrmModalOpen(true)}
            className="min-h-[40px] px-3 rounded-input bg-brand-primary hover:bg-brand-primary-hover text-white text-xs font-bold flex items-center gap-1.5 transition-colors"
          >
            <Building2 className="w-4 h-4" />
            <span className="hidden lg:inline">매물등록·CRM</span>
          </button>
        )}
      </div>
    </header>
  );
}
