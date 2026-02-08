import React, { useEffect, useState } from 'react';
import { ActivityIndicator, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';

import { api, categoryLabel } from '@/api/client';
import { useAppData } from '@/components/AppProvider';
import { Panel, textStyles } from '@/components/ui';
import { theme } from '@/theme';
import { LogCategory } from '@/types';
import { toRelativeDate } from '@/utils/date';

const categories: LogCategory[] = ['feeding', 'pumping', 'medication', 'activity', 'milestone', 'measurement'];

export function LogsScreen() {
  const { selectedChild } = useAppData();
  const [category, setCategory] = useState<LogCategory>('feeding');
  const [loading, setLoading] = useState(false);
  const [items, setItems] = useState<any[]>([]);
  const [error, setError] = useState<string>();

  useEffect(() => {
    const load = async () => {
      if (!selectedChild) {
        setItems([]);
        return;
      }

      setLoading(true);
      setError(undefined);
      try {
        let data: any[] = [];
        switch (category) {
          case 'feeding':
            data = await api.listFeedings(selectedChild.id);
            break;
          case 'pumping':
            data = await api.listPumping(selectedChild.id);
            break;
          case 'medication':
            data = await api.listMedication(selectedChild.id);
            break;
          case 'activity':
            data = await api.listActivities(selectedChild.id);
            break;
          case 'milestone':
            data = await api.listMilestones(selectedChild.id);
            break;
          case 'measurement':
            data = await api.listMeasurements(selectedChild.id);
            break;
        }
        setItems(data);
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Could not load logs');
      } finally {
        setLoading(false);
      }
    };

    void load();
  }, [category, selectedChild]);

  return (
    <View style={styles.root}>
      <View style={styles.header}>
        <Text style={textStyles.title}>Logs</Text>
        <Text style={textStyles.subtitle}>{selectedChild ? `Viewing ${selectedChild.name}` : 'Select or create a child first'}</Text>
      </View>

      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.filters}>
        {categories.map((item) => (
          <Pressable
            key={item}
            onPress={() => setCategory(item)}
            style={[styles.filterChip, category === item && styles.filterChipActive]}
          >
            <Text style={[styles.filterLabel, category === item && styles.filterLabelActive]}>{categoryLabel(item)}</Text>
          </Pressable>
        ))}
      </ScrollView>

      {loading ? <ActivityIndicator style={styles.loading} color={theme.colors.accent} /> : null}
      {error ? <Text style={styles.error}>{error}</Text> : null}

      <ScrollView contentContainerStyle={styles.list}>
        {items.length === 0 ? (
          <Panel>
            <Text style={styles.emptyTitle}>No {categoryLabel(category).toLowerCase()} logs yet.</Text>
            <Text style={textStyles.subtitle}>Use the Add tab for quick logging.</Text>
          </Panel>
        ) : (
          items.map((item) => <LogItem key={item.id} category={category} item={item} />)
        )}
      </ScrollView>
    </View>
  );
}

function LogItem({ category, item }: { category: LogCategory; item: any }) {
  const line1 =
    category === 'feeding'
      ? `${item.feedingType}${item.amountMl ? ` • ${Math.round(item.amountMl)}ml` : ''}`
      : category === 'pumping'
      ? `Pumped ${Math.round(item.amountMl)}ml`
      : category === 'medication'
      ? `${item.name} • ${item.dosage}${item.unit ? ` ${item.unit}` : ''}`
      : category === 'activity'
      ? item.activityType
      : category === 'milestone'
      ? item.title
      : `${item.measurementType} • ${item.value} ${item.unit}`;

  const dateRaw = item.startedAt ?? item.administeredAt ?? item.observedOn ?? item.measuredAt;

  return (
    <Panel>
      <Text style={styles.itemTitle}>{line1}</Text>
      <Text style={styles.itemSubtitle}>{toRelativeDate(dateRaw)}</Text>
      {item.notes ? <Text style={styles.itemNotes}>{item.notes}</Text> : null}
    </Panel>
  );
}

const styles = StyleSheet.create({
  root: {
    flex: 1,
    backgroundColor: theme.colors.bg,
    padding: theme.spacing.lg,
  },
  header: {
    marginBottom: theme.spacing.md,
  },
  filters: {
    gap: theme.spacing.sm,
    paddingBottom: theme.spacing.md,
  },
  filterChip: {
    borderRadius: 999,
    borderWidth: 1,
    borderColor: theme.colors.border,
    paddingHorizontal: theme.spacing.md,
    paddingVertical: theme.spacing.xs,
    backgroundColor: theme.colors.panel,
  },
  filterChipActive: {
    borderColor: theme.colors.accent,
    backgroundColor: theme.colors.accentSoft,
  },
  filterLabel: {
    color: theme.colors.muted,
    fontWeight: '600',
  },
  filterLabelActive: {
    color: theme.colors.accent,
  },
  loading: {
    marginVertical: theme.spacing.md,
  },
  error: {
    color: theme.colors.warning,
    marginBottom: theme.spacing.sm,
  },
  list: {
    gap: theme.spacing.sm,
    paddingBottom: theme.spacing.xl,
  },
  emptyTitle: {
    color: theme.colors.text,
    fontWeight: '700',
    fontSize: 16,
    marginBottom: theme.spacing.xs,
  },
  itemTitle: {
    color: theme.colors.text,
    fontWeight: '700',
    fontSize: 16,
  },
  itemSubtitle: {
    color: theme.colors.muted,
    marginTop: 4,
  },
  itemNotes: {
    color: theme.colors.text,
    marginTop: theme.spacing.sm,
  },
});
