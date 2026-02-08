import React from 'react';
import { ActivityIndicator, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { useNavigation } from '@react-navigation/native';

import { useAppData } from '@/components/AppProvider';
import { Panel, textStyles } from '@/components/ui';
import { theme } from '@/theme';

export function DashboardScreen() {
  const navigation = useNavigation<any>();
  const { children, selectedChild, summary, loading, error, setSelectedChildId, ensureSeedData, refreshAll } = useAppData();

  return (
    <ScrollView style={styles.root} contentContainerStyle={styles.content}>
      <View style={styles.headerRow}>
        <View>
          <Text style={textStyles.title}>BabyLog</Text>
          <Text style={textStyles.subtitle}>Calm tracking for daily care</Text>
        </View>
        <Pressable onPress={() => navigation.navigate('Add')} style={styles.quickAction}>
          <Text style={styles.quickActionLabel}>+ Log</Text>
        </Pressable>
      </View>

      <Panel>
        <Text style={textStyles.label}>Current child</Text>
        <Text style={styles.childName}>{selectedChild?.name ?? 'No child yet'}</Text>
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.chips}>
          {children.map((child) => (
            <Pressable
              key={child.id}
              onPress={() => setSelectedChildId(child.id)}
              style={[styles.chip, selectedChild?.id === child.id && styles.chipActive]}
            >
              <Text style={[styles.chipLabel, selectedChild?.id === child.id && styles.chipLabelActive]}>{child.name}</Text>
            </Pressable>
          ))}
        </ScrollView>
      </Panel>

      {loading ? <ActivityIndicator color={theme.colors.accent} /> : null}
      {error ? <Text style={styles.error}>{error}</Text> : null}

      {!selectedChild ? (
        <Panel>
          <Text style={styles.emptyTitle}>Start with one tap</Text>
          <Text style={textStyles.subtitle}>Create a local demo child profile and begin logging immediately.</Text>
          <View style={styles.emptyActions}>
            <Pressable onPress={() => void ensureSeedData()} style={styles.primaryButton}>
              <Text style={styles.primaryButtonLabel}>Create demo profile</Text>
            </Pressable>
          </View>
        </Panel>
      ) : (
        <View style={styles.grid}>
          <StatCard label="Feedings" value={`${summary?.feedingsCount ?? 0}`} tone="green" />
          <StatCard label="Pumping" value={`${summary?.pumpingCount ?? 0}`} tone="green" />
          <StatCard label="Medicines" value={`${summary?.medicationCount ?? 0}`} tone="amber" />
          <StatCard label="Activities" value={`${summary?.activityCount ?? 0}`} tone="green" />
          <StatCard label="Milestones" value={`${summary?.milestoneCount ?? 0}`} tone="amber" />
          <StatCard label="Measurements" value={`${summary?.measurementCount ?? 0}`} tone="green" />
        </View>
      )}

      <Panel>
        <Text style={textStyles.label}>Today volume</Text>
        <Text style={styles.metricText}>{Math.round(summary?.totalFedMl ?? 0)} ml fed</Text>
        <Text style={styles.metricText}>{Math.round(summary?.totalPumpedMl ?? 0)} ml pumped</Text>
        <Pressable onPress={() => void refreshAll()} style={styles.linkButton}>
          <Text style={styles.linkButtonLabel}>Refresh</Text>
        </Pressable>
      </Panel>
    </ScrollView>
  );
}

function StatCard({ label, value, tone }: { label: string; value: string; tone: 'green' | 'amber' }) {
  return (
    <Panel style={styles.statCard}>
      <Text style={styles.statLabel}>{label}</Text>
      <Text style={[styles.statValue, tone === 'amber' && styles.statValueAmber]}>{value}</Text>
    </Panel>
  );
}

const styles = StyleSheet.create({
  root: {
    flex: 1,
    backgroundColor: theme.colors.bg,
  },
  content: {
    padding: theme.spacing.lg,
    gap: theme.spacing.md,
  },
  headerRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
  },
  quickAction: {
    backgroundColor: theme.colors.accent,
    borderRadius: theme.radius.md,
    paddingHorizontal: theme.spacing.md,
    paddingVertical: theme.spacing.sm,
  },
  quickActionLabel: {
    color: '#ffffff',
    fontWeight: '700',
  },
  childName: {
    fontSize: 20,
    fontWeight: '700',
    color: theme.colors.text,
    marginTop: theme.spacing.xs,
  },
  chips: {
    marginTop: theme.spacing.sm,
    gap: theme.spacing.sm,
  },
  chip: {
    borderRadius: 999,
    borderWidth: 1,
    borderColor: theme.colors.border,
    paddingHorizontal: theme.spacing.md,
    paddingVertical: theme.spacing.xs,
  },
  chipActive: {
    backgroundColor: theme.colors.accentSoft,
    borderColor: theme.colors.accent,
  },
  chipLabel: {
    color: theme.colors.muted,
    fontWeight: '600',
  },
  chipLabelActive: {
    color: theme.colors.accent,
  },
  error: {
    color: theme.colors.warning,
  },
  emptyTitle: {
    fontSize: 18,
    fontWeight: '700',
    color: theme.colors.text,
    marginBottom: theme.spacing.xs,
  },
  emptyActions: {
    marginTop: theme.spacing.md,
  },
  primaryButton: {
    backgroundColor: theme.colors.accent,
    borderRadius: theme.radius.sm,
    paddingVertical: theme.spacing.sm,
    paddingHorizontal: theme.spacing.md,
    alignItems: 'center',
  },
  primaryButtonLabel: {
    color: '#fff',
    fontWeight: '700',
  },
  grid: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: theme.spacing.sm,
  },
  statCard: {
    width: '48%',
    minHeight: 86,
  },
  statLabel: {
    color: theme.colors.muted,
    fontSize: 13,
    marginBottom: theme.spacing.sm,
  },
  statValue: {
    color: theme.colors.accent,
    fontSize: 22,
    fontWeight: '700',
  },
  statValueAmber: {
    color: theme.colors.warning,
  },
  metricText: {
    marginTop: theme.spacing.sm,
    color: theme.colors.text,
    fontSize: 16,
    fontWeight: '600',
  },
  linkButton: {
    marginTop: theme.spacing.sm,
  },
  linkButtonLabel: {
    color: theme.colors.accent,
    fontWeight: '700',
  },
});
