import { create } from 'zustand';
import type { DealType, NLParsedQuery } from '@/types/api';

export interface FilterState {
  dealType: DealType | '';
  safetyOnly: boolean;
  maxDepositKrw: number;
  nlQuery: string;
  parsedQuery: NLParsedQuery | null;
  setDealType: (dealType: DealType | '') => void;
  setSafetyOnly: (safetyOnly: boolean) => void;
  setMaxDepositKrw: (maxDepositKrw: number) => void;
  setNlQuery: (nlQuery: string) => void;
  setParsedQuery: (parsedQuery: NLParsedQuery | null) => void;
  resetFilters: () => void;
}

export const useFilterStore = create<FilterState>((set) => ({
  dealType: '',
  safetyOnly: false,
  maxDepositKrw: 0,
  nlQuery: '',
  parsedQuery: null,

  setDealType: (dealType) => set({ dealType }),
  setSafetyOnly: (safetyOnly) => set({ safetyOnly }),
  setMaxDepositKrw: (maxDepositKrw) => set({ maxDepositKrw }),
  setNlQuery: (nlQuery) => set({ nlQuery }),
  setParsedQuery: (parsedQuery) => set({ parsedQuery }),
  resetFilters: () =>
    set({
      dealType: '',
      safetyOnly: false,
      maxDepositKrw: 0,
      nlQuery: '',
      parsedQuery: null,
    }),
}));
