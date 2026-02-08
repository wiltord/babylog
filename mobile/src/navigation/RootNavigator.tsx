import React from 'react';
import { Ionicons } from '@expo/vector-icons';
import { NavigationContainer } from '@react-navigation/native';
import { createBottomTabNavigator } from '@react-navigation/bottom-tabs';

import { AddEntryScreen } from '@/screens/AddEntryScreen';
import { DashboardScreen } from '@/screens/DashboardScreen';
import { LogsScreen } from '@/screens/LogsScreen';
import { SettingsScreen } from '@/screens/SettingsScreen';
import { TrendsScreen } from '@/screens/TrendsScreen';
import { theme } from '@/theme';

const Tab = createBottomTabNavigator();

export function RootNavigator() {
  return (
    <NavigationContainer>
      <Tab.Navigator
        screenOptions={({ route }) => ({
          headerShown: false,
          tabBarActiveTintColor: theme.colors.accent,
          tabBarInactiveTintColor: theme.colors.muted,
          tabBarStyle: {
            backgroundColor: '#fff',
            borderTopColor: theme.colors.border,
            height: 66,
            paddingTop: 6,
          },
          tabBarIcon: ({ color, size }) => {
            const iconByRoute: Record<string, keyof typeof Ionicons.glyphMap> = {
              Home: 'home-outline',
              Logs: 'list-outline',
              Add: 'add-circle-outline',
              Trends: 'stats-chart-outline',
              Settings: 'options-outline',
            };
            return <Ionicons name={iconByRoute[route.name] ?? 'ellipse-outline'} size={size} color={color} />;
          },
        })}
      >
        <Tab.Screen name="Home" component={DashboardScreen} />
        <Tab.Screen name="Logs" component={LogsScreen} />
        <Tab.Screen name="Add" component={AddEntryScreen} />
        <Tab.Screen name="Trends" component={TrendsScreen} />
        <Tab.Screen name="Settings" component={SettingsScreen} />
      </Tab.Navigator>
    </NavigationContainer>
  );
}
