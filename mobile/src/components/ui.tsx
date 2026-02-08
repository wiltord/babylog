import React from 'react';
import { Pressable, StyleSheet, Text, View, ViewProps } from 'react-native';

import { theme } from '@/theme';

export function Panel(props: ViewProps) {
  return <View {...props} style={[styles.panel, props.style]} />;
}

export function PillButton({ label, onPress }: { label: string; onPress: () => void }) {
  return (
    <Pressable onPress={onPress} style={styles.pill}>
      <Text style={styles.pillLabel}>{label}</Text>
    </Pressable>
  );
}

export const textStyles = StyleSheet.create({
  title: {
    fontSize: 26,
    fontWeight: '700',
    color: theme.colors.text,
  },
  subtitle: {
    fontSize: 14,
    color: theme.colors.muted,
  },
  label: {
    fontSize: 13,
    color: theme.colors.muted,
    fontWeight: '600',
  },
});

const styles = StyleSheet.create({
  panel: {
    backgroundColor: theme.colors.panel,
    borderRadius: theme.radius.md,
    borderWidth: 1,
    borderColor: theme.colors.border,
    padding: theme.spacing.md,
  },
  pill: {
    backgroundColor: theme.colors.accentSoft,
    borderRadius: 999,
    paddingHorizontal: theme.spacing.md,
    paddingVertical: theme.spacing.sm,
    alignSelf: 'flex-start',
  },
  pillLabel: {
    color: theme.colors.accent,
    fontWeight: '700',
  },
});
