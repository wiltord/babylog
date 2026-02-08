export type Child = {
  id: string;
  name: string;
  birthDate: string;
  sex?: string;
  notes?: string;
  createdAt: string;
};

export type DailySummary = {
  feedingsCount: number;
  pumpingCount: number;
  medicationCount: number;
  activityCount: number;
  milestoneCount: number;
  measurementCount: number;
  totalFedMl: number;
  totalPumpedMl: number;
};

export type Feeding = {
  id: string;
  childId: string;
  feedingType: string;
  amountMl?: number;
  side?: string;
  durationMinutes?: number;
  startedAt: string;
  endedAt?: string;
  notes?: string;
};

export type PumpingSession = {
  id: string;
  childId: string;
  amountMl: number;
  side?: string;
  durationMinutes?: number;
  startedAt: string;
  endedAt?: string;
  notes?: string;
};

export type MedicationLog = {
  id: string;
  childId: string;
  name: string;
  dosage: string;
  unit?: string;
  administeredAt: string;
  reason?: string;
  notes?: string;
};

export type ActivityLog = {
  id: string;
  childId: string;
  activityType: string;
  startedAt: string;
  endedAt?: string;
  intensity?: string;
  notes?: string;
};

export type Milestone = {
  id: string;
  childId: string;
  title: string;
  observedOn: string;
  category?: string;
  notes?: string;
};

export type MeasurementLog = {
  id: string;
  childId: string;
  measurementType: string;
  value: number;
  unit: string;
  measuredAt: string;
  notes?: string;
};

export type LogCategory =
  | 'feeding'
  | 'pumping'
  | 'medication'
  | 'activity'
  | 'milestone'
  | 'measurement';
