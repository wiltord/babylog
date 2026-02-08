import React, { useMemo, useState } from 'react';
import { Pressable, ScrollView, StyleSheet, Text, TextInput, View } from 'react-native';

import { api, categoryLabel } from '@/api/client';
import { useAppData } from '@/components/AppProvider';
import { Panel, textStyles } from '@/components/ui';
import { theme } from '@/theme';
import { LogCategory } from '@/types';
import { nowRFC3339, todayISODate } from '@/utils/date';

const categories: LogCategory[] = ['feeding', 'pumping', 'medication', 'activity', 'milestone', 'measurement'];

export function AddEntryScreen() {
  const { selectedChild, refreshAll } = useAppData();
  const [category, setCategory] = useState<LogCategory>('feeding');
  const [status, setStatus] = useState<string>();
  const [notes, setNotes] = useState('');
  const [value1, setValue1] = useState('');
  const [value2, setValue2] = useState('');

  const fields = useMemo(() => {
    switch (category) {
      case 'feeding':
        return { field1: 'Type (breast/bottle)', field2: 'Amount ml (optional)' };
      case 'pumping':
        return { field1: 'Amount ml', field2: 'Side (optional)' };
      case 'medication':
        return { field1: 'Medicine name', field2: 'Dosage' };
      case 'activity':
        return { field1: 'Activity type', field2: 'Intensity (optional)' };
      case 'milestone':
        return { field1: 'Milestone title', field2: 'Category (optional)' };
      case 'measurement':
        return { field1: 'Type (weight/height/temp)', field2: 'Value + unit (e.g. 6.1 kg)' };
    }
  }, [category]);

  const resetInputs = () => {
    setValue1('');
    setValue2('');
    setNotes('');
  };

  const handleSubmit = async () => {
    if (!selectedChild) {
      setStatus('Create/select a child first.');
      return;
    }

    try {
      switch (category) {
        case 'feeding': {
          await api.createFeeding(selectedChild.id, {
            feedingType: value1 || 'bottle',
            amountMl: value2 ? Number(value2) : undefined,
            startedAt: nowRFC3339(),
            notes: notes || undefined,
          });
          break;
        }
        case 'pumping': {
          await api.createPumping(selectedChild.id, {
            amountMl: Number(value1 || 0),
            side: value2 || undefined,
            startedAt: nowRFC3339(),
            notes: notes || undefined,
          });
          break;
        }
        case 'medication': {
          await api.createMedication(selectedChild.id, {
            name: value1 || 'Supplement',
            dosage: value2 || '1',
            administeredAt: nowRFC3339(),
            notes: notes || undefined,
          });
          break;
        }
        case 'activity': {
          await api.createActivity(selectedChild.id, {
            activityType: value1 || 'play',
            intensity: value2 || undefined,
            startedAt: nowRFC3339(),
            notes: notes || undefined,
          });
          break;
        }
        case 'milestone': {
          await api.createMilestone(selectedChild.id, {
            title: value1 || 'New milestone',
            category: value2 || undefined,
            observedOn: todayISODate(),
            notes: notes || undefined,
          });
          break;
        }
        case 'measurement': {
          const [rawValue, unit] = (value2 || '0 kg').split(' ');
          await api.createMeasurement(selectedChild.id, {
            measurementType: value1 || 'weight',
            value: Number(rawValue || 0),
            unit: unit || 'kg',
            measuredAt: nowRFC3339(),
            notes: notes || undefined,
          });
          break;
        }
      }

      resetInputs();
      await refreshAll();
      setStatus(`${categoryLabel(category)} log saved.`);
    } catch (err) {
      setStatus(err instanceof Error ? err.message : 'Could not save entry');
    }
  };

  return (
    <ScrollView style={styles.root} contentContainerStyle={styles.content}>
      <Text style={textStyles.title}>Add Entry</Text>
      <Text style={textStyles.subtitle}>Quick one-hand logging in under 10 seconds.</Text>

      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.filters}>
        {categories.map((item) => (
          <Pressable
            key={item}
            onPress={() => {
              setCategory(item);
              setStatus(undefined);
            }}
            style={[styles.filterChip, category === item && styles.filterChipActive]}
          >
            <Text style={[styles.filterLabel, category === item && styles.filterLabelActive]}>{categoryLabel(item)}</Text>
          </Pressable>
        ))}
      </ScrollView>

      <Panel>
        <Text style={styles.fieldLabel}>{fields.field1}</Text>
        <TextInput value={value1} onChangeText={setValue1} placeholder={fields.field1} style={styles.input} placeholderTextColor={theme.colors.muted} />

        <Text style={styles.fieldLabel}>{fields.field2}</Text>
        <TextInput value={value2} onChangeText={setValue2} placeholder={fields.field2} style={styles.input} placeholderTextColor={theme.colors.muted} />

        <Text style={styles.fieldLabel}>Notes (optional)</Text>
        <TextInput
          value={notes}
          onChangeText={setNotes}
          placeholder="Any context"
          style={[styles.input, styles.notesInput]}
          placeholderTextColor={theme.colors.muted}
          multiline
        />

        <Pressable onPress={() => void handleSubmit()} style={styles.primaryButton}>
          <Text style={styles.primaryButtonLabel}>Save {categoryLabel(category)}</Text>
        </Pressable>

        {status ? <Text style={styles.status}>{status}</Text> : null}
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
  filters: {
    gap: theme.spacing.sm,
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
  fieldLabel: {
    marginTop: theme.spacing.sm,
    marginBottom: 6,
    color: theme.colors.muted,
    fontWeight: '600',
  },
  input: {
    borderWidth: 1,
    borderColor: theme.colors.border,
    borderRadius: theme.radius.sm,
    backgroundColor: '#fff',
    paddingHorizontal: theme.spacing.sm,
    paddingVertical: theme.spacing.sm,
    color: theme.colors.text,
  },
  notesInput: {
    minHeight: 80,
    textAlignVertical: 'top',
  },
  primaryButton: {
    marginTop: theme.spacing.md,
    backgroundColor: theme.colors.accent,
    borderRadius: theme.radius.sm,
    alignItems: 'center',
    paddingVertical: theme.spacing.sm,
  },
  primaryButtonLabel: {
    color: '#fff',
    fontWeight: '700',
  },
  status: {
    marginTop: theme.spacing.sm,
    color: theme.colors.text,
  },
});
