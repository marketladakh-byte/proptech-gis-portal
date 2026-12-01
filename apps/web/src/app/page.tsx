'use client';

import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { AppHubPopover } from '@/components/AppHubPopover';
import { LeftListingDrawer } from '@/components/LeftListingDrawer';
import { MapCanvas } from '@/components/MapCanvas';
import { Modals } from '@/components/Modals';
import { RightDetailDrawer } from '@/components/RightDetailDrawer';
import { TopNavBar } from '@/components/TopNavBar';
import {
  getRadiusListings,
  getViewportListings,
  searchNaturalLanguage,
} from '@/lib/api-client';
import { CHEONGJU_CENTER } from '@/lib/seed-data';
import { useFilterStore } from '@/stores/useFilterStore';
import { useMapStore } from '@/stores/useMapStore';
import { useUIStore } from '@/stores/useUIStore';
import type { ListingSummary, RegionCluster } from '@/types/api';

interface ViewportBounds {
  sw_lat: number;
  sw_lng: number;
  ne_lat: number;
  ne_lng: number;
  zoom: number;
}

function computeFallbackBounds(lat: number, lng: number, zoom: number) {
  const width = typeof window !== 'undefined' && window.innerWidth > 0 ? window.innerWidth : 1440;
  const height =
    typeof window !== 'undefined' && window.innerHeight > 56 ? window.innerHeight - 56 : 844;
  const worldPx = 512 * Math.pow(2, zoom);
  const lngDelta = ((width / 2) * 360) / worldPx;
  const latDelta = ((height / 2) * 360 * Math.cos((lat * Math.PI) / 180)) / worldPx;
  return {
    sw_lat: lat - latDelta,
    sw_lng: lng - lngDelta,
    ne_lat: lat + latDelta,
    ne_lng: lng + lngDelta,
  };
}

export default function PortalPage() {
  const [rawListings, setRawListings] = useState<ListingSummary[]>([]);
  const [clusters, setClusters] = useState<RegionCluster[]>([]);
  const lastBoundsRef = useRef<ViewportBounds | null>(null);
  const fetchSeqRef = useRef(0);
  const skipNextEffectFetchRef = useRef(false);

  const {
    radiusFilter,
    setRadiusFilter,
    setViewport,
  } = useMapStore();

  const {
    dealType,
    safetyOnly,
    maxDepositKrw,
    parsedQuery,
    setDealType,
    setSafetyOnly,
    setMaxDepositKrw,
    setParsedQuery,
    resetFilters,
  } = useFilterStore();

  const {
    favorites,
    favoritesOnly,
    userBudget,
    toastMessage,
    showToast,
    clearToast,
  } = useUIStore();

  // Auto-dismiss toast
  useEffect(() => {
    if (!toastMessage) return;
    const timer = setTimeout(() => clearToast(), 3500);
    return () => clearTimeout(timer);
  }, [toastMessage, clearToast]);

  const fetchViewportData = useCallback(
    async (bounds?: ViewportBounds) => {
      if (radiusFilter) return;

      const seq = ++fetchSeqRef.current;
      const effectiveBounds = bounds ?? lastBoundsRef.current;
      const storeState = useMapStore.getState();
      const z = effectiveBounds?.zoom ?? storeState.zoom;
      const fallbackBounds = computeFallbackBounds(storeState.lat, storeState.lng, z);

      const res = await getViewportListings({
        sw_lat: effectiveBounds?.sw_lat ?? fallbackBounds.sw_lat,
        sw_lng: effectiveBounds?.sw_lng ?? fallbackBounds.sw_lng,
        ne_lat: effectiveBounds?.ne_lat ?? fallbackBounds.ne_lat,
        ne_lng: effectiveBounds?.ne_lng ?? fallbackBounds.ne_lng,
        zoom: z,
        deal_type: dealType,
        max_deposit: maxDepositKrw,
        safety_only: safetyOnly,
        region: parsedQuery?.region,
      });

      if (seq !== fetchSeqRef.current) return;

      if (res.mode === 'clusters') {
        setClusters(res.clusters ?? []);
        setRawListings([]);
      } else {
        setClusters([]);
        setRawListings(res.listings ?? []);
      }
    },
    [dealType, maxDepositKrw, safetyOnly, parsedQuery, radiusFilter]
  );

  const handleViewportMoved = useCallback(
    (bounds: ViewportBounds) => {
      lastBoundsRef.current = bounds;
      fetchViewportData(bounds);
    },
    [fetchViewportData]
  );

  useEffect(() => {
    if (radiusFilter) return;

    if (skipNextEffectFetchRef.current) {
      skipNextEffectFetchRef.current = false;
      return;
    }

    if (lastBoundsRef.current) {
      fetchViewportData(lastBoundsRef.current);
      return;
    }

    fetchViewportData();
  }, [fetchViewportData, radiusFilter]);

  const handleNLSearch = useCallback(
    async (query: string) => {
      const trimmed = query.trim();
      if (!trimmed) {
        setParsedQuery(null);
        setDealType('');
        setMaxDepositKrw(0);
        setRadiusFilter(null);
        return;
      }

      const totalBudget = userBudget.equityKrw + userBudget.loanLimitKrw;
      const res = await searchNaturalLanguage({
        query: trimmed,
        user_budget_krw: totalBudget,
      });

      skipNextEffectFetchRef.current = true;
      lastBoundsRef.current = null;
      setRadiusFilter(null);
      setParsedQuery(res.parsed);
      if (res.parsed.deal_type) setDealType(res.parsed.deal_type);
      if (res.parsed.max_deposit_krw > 0) setMaxDepositKrw(res.parsed.max_deposit_krw);
      if (res.parsed.safety_only) setSafetyOnly(true);
      setViewport(res.parsed.center_lat, res.parsed.center_lng, 14);
      setClusters([]);
      setRawListings(res.results);
      showToast(`AI 검색 완료: ${res.results.length}건 매물`);
    },
    [
      setDealType,
      setMaxDepositKrw,
      setParsedQuery,
      setRadiusFilter,
      setSafetyOnly,
      setViewport,
      showToast,
      userBudget.equityKrw,
      userBudget.loanLimitKrw,
    ]
  );

  const handleRadiusPick = useCallback(
    async (pickLat: number, pickLng: number) => {
      const radiusM = 500;
      setRadiusFilter({ lat: pickLat, lng: pickLng, radiusM });
      const res = await getRadiusListings({
        lat: pickLat,
        lng: pickLng,
        radius_m: radiusM,
        deal_type: dealType,
        safety_only: safetyOnly,
      });
      setClusters([]);
      setRawListings(res.listings);
      showToast(`반경 내 매물 ${res.total}건 필터링됨`);
    },
    [dealType, safetyOnly, setRadiusFilter, showToast]
  );

  const handleClearRadius = useCallback(() => {
    setRadiusFilter(null);
    showToast('반경 필터가 해제되었습니다');
  }, [setRadiusFilter, showToast]);

  const handleResetFilters = useCallback(() => {
    lastBoundsRef.current = null;
    resetFilters();
    setRadiusFilter(null);
    setViewport(CHEONGJU_CENTER.lat, CHEONGJU_CENTER.lng, CHEONGJU_CENTER.zoom);
    fetchViewportData();
    showToast('모든 필터가 초기화되었습니다');
  }, [fetchViewportData, resetFilters, setRadiusFilter, setViewport, showToast]);

  const visibleListings = useMemo(() => {
    return rawListings.filter((item) => {
      if (dealType && item.deal_type !== dealType) return false;
      if (safetyOnly && item.safety_grade !== 'SAFE') return false;
      if (maxDepositKrw > 0 && item.deposit_krw > maxDepositKrw) return false;
      if (favoritesOnly && !favorites.includes(item.id)) return false;
      return true;
    });
  }, [rawListings, dealType, safetyOnly, maxDepositKrw, favoritesOnly, favorites]);

  return (
    <div className="relative w-screen h-screen overflow-hidden bg-surface-canvas">
      <TopNavBar onSearchSubmit={handleNLSearch} />

      <MapCanvas
        listings={visibleListings}
        clusters={clusters}
        onRadiusPick={handleRadiusPick}
        onViewportMoved={handleViewportMoved}
      />

      <LeftListingDrawer
        listings={visibleListings}
        onClearRadius={handleClearRadius}
        onResetFilters={handleResetFilters}
      />

      <RightDetailDrawer listings={rawListings} />

      <AppHubPopover listings={visibleListings} />

      <Modals listings={visibleListings} onListingsChanged={() => fetchViewportData()} />

      {/* Global Toast Notification */}
      {toastMessage && (
        <div
          role="status"
          aria-live="polite"
          data-testid="global-toast"
          className="fixed bottom-6 left-1/2 -translate-x-1/2 z-system-modal px-4 py-2.5 rounded-pill bg-slate-900 text-white text-xs font-bold shadow-2xl tabular-nums"
        >
          {toastMessage}
        </div>
      )}
    </div>
  );
}
