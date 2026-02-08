import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';

import { api } from '@/api/client';
import { Child, DailySummary } from '@/types';
import { todayISODate } from '@/utils/date';

type AppContextType = {
  children: Child[];
  selectedChild?: Child;
  summary?: DailySummary;
  loading: boolean;
  error?: string;
  setSelectedChildId: (childId: string) => void;
  refreshAll: () => Promise<void>;
  ensureSeedData: () => Promise<void>;
};

const AppContext = createContext<AppContextType | undefined>(undefined);

export function AppProvider({ children }: { children: React.ReactNode }) {
  const [childList, setChildList] = useState<Child[]>([]);
  const [selectedChildId, setSelectedChildId] = useState<string>();
  const [summary, setSummary] = useState<DailySummary>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>();

  const selectedChild = useMemo(() => childList.find((c) => c.id === selectedChildId) ?? childList[0], [childList, selectedChildId]);

  const refreshAll = useCallback(async () => {
    setLoading(true);
    setError(undefined);
    try {
      const childrenData = await api.listChildren();
      setChildList(childrenData);

      const activeChildId = selectedChildId ?? childrenData[0]?.id;
      if (activeChildId) {
        const nextSummary = await api.dailySummary(activeChildId, todayISODate());
        setSummary(nextSummary);
        setSelectedChildId(activeChildId);
      } else {
        setSummary(undefined);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }, [selectedChildId]);

  const ensureSeedData = useCallback(async () => {
    try {
      await api.seedDev();
      await refreshAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Seed failed');
    }
  }, [refreshAll]);

  useEffect(() => {
    void refreshAll();
  }, [refreshAll]);

  const value: AppContextType = {
    children: childList,
    selectedChild,
    summary,
    loading,
    error,
    setSelectedChildId,
    refreshAll,
    ensureSeedData,
  };

  return <AppContext.Provider value={value}>{children}</AppContext.Provider>;
}

export function useAppData() {
  const ctx = useContext(AppContext);
  if (!ctx) {
    throw new Error('useAppData must be used inside AppProvider');
  }
  return ctx;
}
