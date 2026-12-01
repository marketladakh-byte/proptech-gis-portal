import React from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import { AppHubPopover } from '@/components/AppHubPopover';
import { LeftListingDrawer } from '@/components/LeftListingDrawer';
import { RightDetailDrawer } from '@/components/RightDetailDrawer';
import { TopNavBar } from '@/components/TopNavBar';
import { SEED_LISTINGS } from '@/lib/seed-data';
import { useFilterStore } from '@/stores/useFilterStore';
import { useMapStore } from '@/stores/useMapStore';
import { useUIStore } from '@/stores/useUIStore';

describe('DRS v1.2.0 Map-First UI Components', () => {
  beforeEach(() => {
    useUIStore.setState({
      areaUnit: 'pyeong',
      leftDrawerOpen: true,
      appHubOpen: false,
      favoritesOnly: false,
      role: 'BUYER',
    });
    useFilterStore.getState().resetFilters();
    useMapStore.getState().resetMap();
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('offline')));
  });

  it('renders TopNavBar with area unit toggle, active map badge, and app launcher', () => {
    const onSearch = vi.fn();
    render(<TopNavBar onSearchSubmit={onSearch} />);

    expect(screen.getByTestId('active-map-badge')).toHaveTextContent('MapLibre · 일반');
    const unitBtn = screen.getByTestId('area-unit-toggle');
    expect(unitBtn).toHaveTextContent('평 기준');

    fireEvent.click(unitBtn);
    expect(unitBtn).toHaveTextContent('㎡ 기준');

    const input = screen.getByLabelText('통합 및 AI 자연어 검색');
    fireEvent.change(input, { target: { value: '오창읍 전세 3억 이하' } });
    fireEvent.submit(input.closest('form')!);
    expect(onSearch).toHaveBeenCalledWith('오창읍 전세 3억 이하');
  });

  it('toggles AppHubPopover from #app-launcher-btn', () => {
    render(
      <>
        <TopNavBar onSearchSubmit={vi.fn()} />
        <AppHubPopover listings={SEED_LISTINGS} />
      </>
    );

    expect(screen.queryByRole('dialog', { name: '앱 허브 메뉴' })).not.toBeInTheDocument();
    fireEvent.click(document.getElementById('app-launcher-btn')!);
    expect(screen.getByRole('dialog', { name: '앱 허브 메뉴' })).toBeInTheDocument();
    expect(screen.getByText('청주·오창 GIS 앱 허브')).toBeInTheDocument();
  });

  it('renders LeftListingDrawer with horizontal collapse/expand and empty state recovery', () => {
    const onClearRadius = vi.fn();
    const onResetFilters = vi.fn();

    const { rerender } = render(
      <LeftListingDrawer
        listings={SEED_LISTINGS.slice(0, 2)}
        onClearRadius={onClearRadius}
        onResetFilters={onResetFilters}
      />
    );

    expect(screen.getByTestId('left-listing-drawer')).toHaveClass('translate-x-0');
    fireEvent.click(screen.getByTestId('collapse-left-drawer-btn'));
    expect(screen.getByTestId('left-listing-drawer')).toHaveClass('-translate-x-full');
    expect(screen.getByTestId('expand-left-drawer-btn')).toHaveTextContent('매물목록 (2건)');

    rerender(
      <LeftListingDrawer
        listings={[]}
        onClearRadius={onClearRadius}
        onResetFilters={onResetFilters}
      />
    );

    expect(screen.getByTestId('empty-listings-state')).toBeInTheDocument();
    expect(screen.getByText('조건에 맞는 매물이 없습니다')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: '필터 초기화' }));
    expect(onResetFilters).toHaveBeenCalled();

    fireEvent.click(screen.getByRole('button', { name: '반경 필터 해제' }));
    expect(onClearRadius).toHaveBeenCalled();
  });

  it('opens RightDetailDrawer on listing selection and closes on ESC', async () => {
    useMapStore.getState().setSelectedListingId(SEED_LISTINGS[0].id);
    render(<RightDetailDrawer />);

    expect(screen.getByTestId('right-detail-drawer')).toBeInTheDocument();
    expect(await screen.findByTestId('safety-traffic-light')).toBeInTheDocument();

    fireEvent.keyDown(window, { key: 'Escape' });
    expect(useMapStore.getState().selectedListingId).toBeNull();
  });
});
