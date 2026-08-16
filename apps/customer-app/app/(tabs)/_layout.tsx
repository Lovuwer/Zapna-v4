import { Tabs } from 'expo-router';
import { BottomBarRenderer } from '../../src/components/feed/BottomBarRenderer';

// The cart snackbar is mounted once at the root layout (app/_layout.tsx) so a single
// instance floats over every screen; it is not mounted per-tab.
export default function TabLayout() {
  return (
    <Tabs
      screenOptions={{ headerShown: false }}
      tabBar={(props) => <BottomBarRenderer {...props} />}
    >
      <Tabs.Screen name="index" options={{ title: 'Home' }} />
      <Tabs.Screen name="categories" options={{ title: 'Categories' }} />
      <Tabs.Screen name="daily-picks" options={{ title: 'Daily picks' }} />
    </Tabs>
  );
}
