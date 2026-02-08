import {
  ActivityLog,
  Child,
  DailySummary,
  Feeding,
  LogCategory,
  MeasurementLog,
  MedicationLog,
  Milestone,
  PumpingSession,
} from '@/types';

const API_BASE = process.env.EXPO_PUBLIC_API_URL ?? 'http://localhost:8080/api/v1';

type ApiErrorPayload = {
  error?: {
    code?: string;
    message?: string;
  };
};

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
    ...init,
  });

  if (!res.ok) {
    let message = `Request failed with ${res.status}`;
    try {
      const payload = (await res.json()) as ApiErrorPayload;
      message = payload.error?.message ?? message;
    } catch {
      // no-op fallback
    }
    throw new Error(message);
  }

  if (res.status === 204) {
    return undefined as T;
  }

  return (await res.json()) as T;
}

export const api = {
  listChildren: () => request<Child[]>('/children'),
  seedDev: () => request<Child>('/dev/seed', { method: 'POST' }),
  createChild: (input: { name: string; birthDate: string; sex?: string; notes?: string }) =>
    request<Child>('/children', { method: 'POST', body: JSON.stringify(input) }),
  dailySummary: (childId: string, date: string) =>
    request<DailySummary>(`/children/${childId}/summary?date=${date}`),

  listFeedings: (childId: string) => request<Feeding[]>(`/children/${childId}/feedings`),
  createFeeding: (
    childId: string,
    input: {
      feedingType: string;
      amountMl?: number;
      side?: string;
      durationMinutes?: number;
      startedAt: string;
      endedAt?: string;
      notes?: string;
    }
  ) => request<Feeding>(`/children/${childId}/feedings`, { method: 'POST', body: JSON.stringify(input) }),

  listPumping: (childId: string) => request<PumpingSession[]>(`/children/${childId}/pumping`),
  createPumping: (
    childId: string,
    input: { amountMl: number; side?: string; durationMinutes?: number; startedAt: string; endedAt?: string; notes?: string }
  ) => request<PumpingSession>(`/children/${childId}/pumping`, { method: 'POST', body: JSON.stringify(input) }),

  listMedication: (childId: string) => request<MedicationLog[]>(`/children/${childId}/medications`),
  createMedication: (
    childId: string,
    input: { name: string; dosage: string; unit?: string; administeredAt: string; reason?: string; notes?: string }
  ) => request<MedicationLog>(`/children/${childId}/medications`, { method: 'POST', body: JSON.stringify(input) }),

  listActivities: (childId: string) => request<ActivityLog[]>(`/children/${childId}/activities`),
  createActivity: (
    childId: string,
    input: { activityType: string; startedAt: string; endedAt?: string; intensity?: string; notes?: string }
  ) => request<ActivityLog>(`/children/${childId}/activities`, { method: 'POST', body: JSON.stringify(input) }),

  listMilestones: (childId: string) => request<Milestone[]>(`/children/${childId}/milestones`),
  createMilestone: (
    childId: string,
    input: { title: string; observedOn: string; category?: string; notes?: string }
  ) => request<Milestone>(`/children/${childId}/milestones`, { method: 'POST', body: JSON.stringify(input) }),

  listMeasurements: (childId: string) => request<MeasurementLog[]>(`/children/${childId}/measurements`),
  createMeasurement: (
    childId: string,
    input: { measurementType: string; value: number; unit: string; measuredAt: string; notes?: string }
  ) => request<MeasurementLog>(`/children/${childId}/measurements`, { method: 'POST', body: JSON.stringify(input) }),
};

export function categoryLabel(category: LogCategory): string {
  const labels: Record<LogCategory, string> = {
    feeding: 'Feeding',
    pumping: 'Pumping',
    medication: 'Medicine',
    activity: 'Activity',
    milestone: 'Milestone',
    measurement: 'Measurement',
  };
  return labels[category];
}
