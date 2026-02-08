import React from 'react';
import { ScrollView, StyleSheet, Text, View } from 'react-native';

import { useAppData } from '@/components/AppProvider';
import { Panel, textStyles } from '@/components/ui';
import { theme } from '@/theme';

export function TrendsScreen() {
  const { summary, selectedChild } = useAppData();

  const cards = [
    { label: 'Feeding frequency', detail: `${summary?.feedingsCount ?? 0} logs today` },
    { label: 'Pumping output', detail: `${Math.round(summary?.totalPumpedMl ?? 0)} ml today` },
    { label: 'Medication adherence', detail: `${summary?.medicationCount ?? 0} dose logs today` },
    { label: 'Activity cadence', detail: `${summary?.activityCount ?? 0} sessions today` },
    { label: 'Growth observations', detail: `${summary?.measurementCount ?? 0} measurements today` },
  ];

  return (
    <ScrollView style={styles.root} contentContainerStyle={styles.content}>
      <Text style={textStyles.title}>Trends</Text>
      <Text style={textStyles.subtitle}>{selectedChild ? `${selectedChild.name}'s snapshot` : 'Select a child to see trends'}</Text>

      {cards.map((card) => (
        <Panel key={card.label}>
          <Text style={styles.cardTitle}>{card.label}</Text>
          <Text style={styles.cardDetail}>{card.detail}</Text>
          <View style={styles.barTrack}>
            <View style={[styles.barFill, { width: `${Math.min(100, (summary?.feedingsCount ?? 1) * 12)}%` }]} />
          </View>
        </Panel>
      ))}

      <Panel>
        <Text style={styles.noteTitle}>Next iteration</Text>
        <Text style={styles.noteText}>This screen currently uses day-level aggregates. A 7/30 day chart API is planned for richer trend lines.</Text>
      </Panel>
    </ScrollView>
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
  cardTitle: {
    color: theme.colors.text,
    fontWeight: '700',
    fontSize: 16,
  },
  cardDetail: {
    marginTop: 6,
    color: theme.colors.muted,
  },
  barTrack: {
    marginTop: theme.spacing.sm,
    height: 7,
    borderRadius: 999,
    backgroundColor: theme.colors.panelAlt,
    overflow: 'hidden',
  },
  barFill: {
    height: '100%',
    backgroundColor: theme.colors.accent,
  },
  noteTitle: {
    color: theme.colors.text,
    fontWeight: '700',
  },
  noteText: {
    marginTop: 6,
    color: theme.colors.muted,
    lineHeight: 20,
  },
});
