import React, { useCallback, useMemo } from "react";
import { DarkTheme, DefaultTheme, NavigationContainer, createNavigationContainerRef } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { useQuery } from "@tanstack/react-query";
import { listMatches } from "../api/matches";
import { queryKeys } from "../api/queryKeys";
import { useNotifications } from "../hooks/useNotifications";
import { RealtimeProvider } from "../realtime/RealtimeProvider";
import { useRealtimeConnected } from "../realtime/state";
import ActivityScreen from "../screens/activity/ActivityScreen";
import ForgotPasswordScreen from "../screens/auth/ForgotPasswordScreen";
import LoginScreen from "../screens/auth/LoginScreen";
import RegisterScreen from "../screens/auth/RegisterScreen";
import WelcomeScreen from "../screens/auth/WelcomeScreen";
import DiscoverScreen from "../screens/discover/DiscoverScreen";
import ConversationScreen from "../screens/matches/ConversationScreen";
import MatchCelebrationScreen from "../screens/matches/MatchCelebrationScreen";
import MatchesScreen from "../screens/matches/MatchesScreen";
import OnboardingScreen from "../screens/onboarding/OnboardingScreen";
import AccountScreen from "../screens/profile/AccountScreen";
import EditProfileScreen from "../screens/profile/EditProfileScreen";
import PreferencesScreen from "../screens/profile/PreferencesScreen";
import PrivacyScreen from "../screens/profile/PrivacyScreen";
import ProfileDetailScreen from "../screens/profile/ProfileDetailScreen";
import ProfileScreen from "../screens/profile/ProfileScreen";
import { useSession } from "../session/SessionProvider";
import { useTheme } from "../theme";
import { Button, EmptyState, Loading, Screen, Text } from "../shared/ui";
import type { AppStackParamList, AuthStackParamList, MainTabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const AppStack = createNativeStackNavigator<AppStackParamList>();
const Tabs = createBottomTabNavigator<MainTabParamList>();
const navigationRef = createNavigationContainerRef<AppStackParamList>();

function TabGlyph({ glyph, color }: { glyph: string; color: string }) {
  return <Text style={{ color, fontSize: 20, lineHeight: 24 }}>{glyph}</Text>;
}

function MainTabs() {
  const { colors } = useTheme();
  const notifications = useNotifications();
  const connected = useRealtimeConnected();
  const matches = useQuery({
    queryKey: queryKeys.matches,
    queryFn: () => listMatches(),
    refetchInterval: connected ? false : 30_000
  });
  const unreadMessages = (matches.data ?? []).reduce((total, match) => total + match.unreadCount, 0);
  const unreadNotifications = notifications.data?.unreadCount ?? 0;

  return (
    <Tabs.Navigator
      screenOptions={{
        headerShown: false,
        tabBarActiveTintColor: colors.accentText,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border },
        tabBarLabelStyle: { fontSize: 11, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: colors.accent, color: colors.onAccent, fontSize: 10 }
      }}
    >
      <Tabs.Screen
        name="Discover"
        component={DiscoverScreen}
        options={{ tabBarTestID: "tab-discover", tabBarIcon: ({ color }) => <TabGlyph glyph="✦" color={color} /> }}
      />
      <Tabs.Screen
        name="Matches"
        component={MatchesScreen}
        options={{
          tabBarTestID: "tab-matches",
          tabBarBadge: unreadMessages > 0 ? unreadMessages : undefined,
          tabBarIcon: ({ color }) => <TabGlyph glyph="♡" color={color} />
        }}
      />
      <Tabs.Screen
        name="Activity"
        component={ActivityScreen}
        options={{
          tabBarTestID: "tab-activity",
          tabBarBadge: unreadNotifications > 0 ? unreadNotifications : undefined,
          tabBarIcon: ({ color }) => <TabGlyph glyph="☆" color={color} />
        }}
      />
      <Tabs.Screen
        name="Profile"
        component={ProfileScreen}
        options={{ tabBarTestID: "tab-profile", tabBarIcon: ({ color }) => <TabGlyph glyph="◯" color={color} /> }}
      />
    </Tabs.Navigator>
  );
}

function AuthNavigator() {
  const { colors } = useTheme();
  return (
    <AuthStack.Navigator
      screenOptions={{
        headerTitle: "",
        headerShadowVisible: false,
        headerStyle: { backgroundColor: colors.background },
        headerTintColor: colors.text,
        contentStyle: { backgroundColor: colors.background }
      }}
    >
      <AuthStack.Screen name="Welcome" component={WelcomeScreen} options={{ headerShown: false }} />
      <AuthStack.Screen name="Login" component={LoginScreen} />
      <AuthStack.Screen name="Register" component={RegisterScreen} />
      <AuthStack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
    </AuthStack.Navigator>
  );
}

function AppNavigator() {
  const { colors } = useTheme();
  return (
    <AppStack.Navigator
      screenOptions={{
        headerShadowVisible: false,
        headerStyle: { backgroundColor: colors.background },
        headerTintColor: colors.text,
        headerTitleStyle: { fontWeight: "600" },
        headerBackTitle: "Back",
        contentStyle: { backgroundColor: colors.background }
      }}
    >
      <AppStack.Screen name="Tabs" component={MainTabs} options={{ headerShown: false }} />
      <AppStack.Screen name="Conversation" component={ConversationScreen} />
      <AppStack.Screen name="ProfileDetail" component={ProfileDetailScreen} />
      <AppStack.Screen name="EditProfile" component={EditProfileScreen} options={{ title: "Edit profile" }} />
      <AppStack.Screen name="Preferences" component={PreferencesScreen} options={{ title: "Discovery preferences" }} />
      <AppStack.Screen name="Privacy" component={PrivacyScreen} options={{ title: "Privacy & safety" }} />
      <AppStack.Screen name="Account" component={AccountScreen} options={{ title: "Account" }} />
      <AppStack.Screen
        name="MatchCelebration"
        component={MatchCelebrationScreen}
        options={{ presentation: "transparentModal", headerShown: false, animation: "fade", contentStyle: { backgroundColor: "transparent" } }}
      />
    </AppStack.Navigator>
  );
}

export function RootNavigator() {
  const theme = useTheme();
  const { status, me, bootError, refreshMe, signOut } = useSession();

  const navigationTheme = useMemo(() => {
    const base = theme.dark ? DarkTheme : DefaultTheme;
    return {
      ...base,
      colors: {
        ...base.colors,
        background: theme.colors.background,
        card: theme.colors.surface,
        border: theme.colors.border,
        primary: theme.colors.accent,
        text: theme.colors.text,
        notification: theme.colors.accent
      }
    };
  }, [theme]);

  const openConversation = useCallback((matchId: string, name?: string) => {
    if (navigationRef.isReady()) {
      navigationRef.navigate("Conversation", { matchId, name });
    }
  }, []);

  if (status === "booting") {
    return (
      <Screen>
        <Loading label="Opening Lueur…" />
      </Screen>
    );
  }

  if (status === "error") {
    return (
      <Screen edges={["top", "bottom"]}>
        <EmptyState glyph="!" title="We can't reach Lueur" message={bootError ?? undefined} actionLabel="Try again" onAction={() => void refreshMe()} />
        <Button label="Sign out" variant="ghost" onPress={() => void signOut()} />
      </Screen>
    );
  }

  return (
    <NavigationContainer theme={navigationTheme} ref={navigationRef}>
      {status === "signedOut" ? <AuthNavigator /> : null}
      {status === "onboarding" ? <OnboardingScreen /> : null}
      {status === "ready" && me ? (
        <>
          <RealtimeProvider userId={me.id} onOpenConversation={openConversation} />
          <AppNavigator />
        </>
      ) : null}
    </NavigationContainer>
  );
}
