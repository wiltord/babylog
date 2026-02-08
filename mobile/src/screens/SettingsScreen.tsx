import React from 'react';
import { Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';

import { useAppData } from '@/components/AppProvider';
import { Panel, textStyles } from '@/components/ui';
import { theme } from '@/theme';

export function SettingsScreen() {
  const { selectedChild, children, ensureSeedData, refreshAll } = useAppData();

  return (
    <ScrollView style={styles.root} contentContainerStyle={styles.content}>
      <Text style={textStyles.title}>Settings</Text>
      <Text style={textStyles.subtitle}>Development-focused controls and environment information.</Text>

      <Panel>
        <Text style={styles.sectionTitle}>Current profile</Text>
        <Text style={styles.line}>Selected child: {selectedChild?.name ?? 'None'}</Text>
        <Text style={styles.line}>Profiles loaded: {children.length}</Text>
      </Panel>

      <Panel>
        <Text style={styles.sectionTitle}>Actions</Text>
        <View style={styles.row}>
          <Pressable style={styles.button} onPress={() => void ensureSeedData()}>
            <Text style={styles.buttonLabel}>Create demo child</Text>
          </Pressable>
          <Pressable style={styles.buttonSecondary} onPress={() => void refreshAll()}>
            <Text style={styles.buttonSecondaryLabel}>Refresh data</Text>
          </Pressable>
        </View>
      </Panel>

      <Panel>
        <Text style={styles.sectionTitle}>API configuration</Text>
        <Text style={styles.line}>EXPO_PUBLIC_API_URL defaults to http://host.docker.internal:8080/api/v1.</Text>
        <Text style={styles.line}>For Android emulator outside Docker, use http://10.0.2.2:8080/api/v1.</Text>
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
  sectionTitle: {
    color: theme.colors.text,
    fontWeight: '700',
    fontSize: 16,
    marginBottom: theme.spacing.sm,
  },
  line: {
    color: theme.colors.muted,
    marginBottom: 6,
    lineHeight: 20,
  },
  row: {
    flexDirection: 'row',
    gap: theme.spacing.sm,
    flexWrap: 'wrap',
  },
  button: {
    backgroundColor: theme.colors.accent,
    borderRadius: theme.radius.sm,
    paddingHorizontal: theme.spacing.md,
    paddingVertical: theme.spacing.sm,
  },
  buttonLabel: {
    color: '#fff',
    fontWeight: '700',
  },
  buttonSecondary: {
    backgroundColor: theme.colors.accentSoft,
    borderRadius: theme.radius.sm,
    paddingHorizontal: theme.spacing.md,
    paddingVertical: theme.spacing.sm,
  },
  buttonSecondaryLabel: {
    color: theme.colors.accent,
    fontWeight: '700',
  },
});
