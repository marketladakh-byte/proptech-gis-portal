import { create } from 'zustand';
import type { AreaUnit, NotificationItem, UserRole } from '@/types/api';
import { SEED_NOTIFICATIONS } from '@/lib/seed-data';

export interface UserBudget {
  equityKrw: number;
  loanLimitKrw: number;
}

export interface UIState {
  areaUnit: AreaUnit;
  leftDrawerOpen: boolean;
  favoritesOnly: boolean;
  appHubOpen: boolean;
  settingsModalOpen: boolean;
  notificationsOpen: boolean;
  budgetDrawerOpen: boolean;
  crmModalOpen: boolean;
  compareModalOpen: boolean;
  role: UserRole;
  favorites: string[];
  compareIds: string[];
  notifications: NotificationItem[];
  userBudget: UserBudget;
  toastMessage: string | null;

  toggleAreaUnit: () => void;
  setAreaUnit: (unit: AreaUnit) => void;
  setLeftDrawerOpen: (open: boolean) => void;
  setFavoritesOnly: (only: boolean) => void;
  setAppHubOpen: (open: boolean) => void;
  setSettingsModalOpen: (open: boolean) => void;
  setNotificationsOpen: (open: boolean) => void;
  setBudgetDrawerOpen: (open: boolean) => void;
  setCrmModalOpen: (open: boolean) => void;
  setCompareModalOpen: (open: boolean) => void;
  setRole: (role: UserRole) => void;
  toggleFavorite: (id: string) => void;
  toggleCompare: (id: string) => void;
  markAllNotificationsRead: () => void;
  setUserBudget: (budget: UserBudget) => void;
  showToast: (message: string) => void;
  clearToast: () => void;
}

export const useUIStore = create<UIState>((set) => ({
  areaUnit: 'pyeong',
  leftDrawerOpen: true,
  favoritesOnly: false,
  appHubOpen: false,
  settingsModalOpen: false,
  notificationsOpen: false,
  budgetDrawerOpen: false,
  crmModalOpen: false,
  compareModalOpen: false,
  role: 'BUYER',
  favorites: ['11111111-1111-4111-8111-111111111101'],
  compareIds: [],
  notifications: SEED_NOTIFICATIONS,
  userBudget: {
    equityKrw: 150_000_000,
    loanLimitKrw: 250_000_000,
  },
  toastMessage: null,

  toggleAreaUnit: () =>
    set((state) => ({ areaUnit: state.areaUnit === 'pyeong' ? 'sqm' : 'pyeong' })),
  setAreaUnit: (areaUnit) => set({ areaUnit }),
  setLeftDrawerOpen: (leftDrawerOpen) => set({ leftDrawerOpen }),
  setFavoritesOnly: (favoritesOnly) => set({ favoritesOnly }),
  setAppHubOpen: (appHubOpen) => set({ appHubOpen }),
  setSettingsModalOpen: (settingsModalOpen) => set({ settingsModalOpen }),
  setNotificationsOpen: (notificationsOpen) => set({ notificationsOpen }),
  setBudgetDrawerOpen: (budgetDrawerOpen) => set({ budgetDrawerOpen }),
  setCrmModalOpen: (crmModalOpen) => set({ crmModalOpen }),
  setCompareModalOpen: (compareModalOpen) => set({ compareModalOpen }),
  setRole: (role) => set({ role }),
  toggleFavorite: (id) =>
    set((state) => ({
      favorites: state.favorites.includes(id)
        ? state.favorites.filter((f) => f !== id)
        : [...state.favorites, id],
    })),
  toggleCompare: (id) =>
    set((state) => {
      if (state.compareIds.includes(id)) {
        return { compareIds: state.compareIds.filter((c) => c !== id) };
      }
      if (state.compareIds.length >= 3) {
        return { toastMessage: '최대 3개 매물까지 비교할 수 있습니다' };
      }
      return { compareIds: [...state.compareIds, id] };
    }),
  markAllNotificationsRead: () =>
    set((state) => ({
      notifications: state.notifications.map((n) => ({ ...n, read: true })),
    })),
  setUserBudget: (userBudget) => set({ userBudget }),
  showToast: (toastMessage) => set({ toastMessage }),
  clearToast: () => set({ toastMessage: null }),
}));
