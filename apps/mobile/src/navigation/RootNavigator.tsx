import React, { useEffect, useMemo, useState } from "react";
import { DarkTheme, DefaultTheme, NavigationContainer, createNavigationContainerRef } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../api/client";
import { ForgotPasswordScreen } from "../features/auth/ForgotPasswordScreen";
import { SignInScreen } from "../features/auth/SignInScreen";
import { SignUpScreen } from "../features/auth/SignUpScreen";
import { ChatScreen } from "../features/chat/ChatScreen";
import { DiscoverScreen } from "../features/discover/DiscoverScreen";
import { MatchesScreen } from "../features/matches/MatchesScreen";
import { NotificationsScreen } from "../features/notifications/NotificationsScreen";
import { OnboardingScreen } from "../features/onboarding/OnboardingScreen";
import { EditProfileScreen } from "../features/profile/EditProfileScreen";
import { MeScreen } from "../features/profile/MeScreen";
import { ProfileDetailScreen } from "../features/profile/ProfileDetailScreen";
import { BlockedScreen } from "../features/settings/BlockedScreen";
import { SettingsScreen } from "../features/settings/SettingsScreen";
import { useAuth } from "../state/auth";
import { useMatches, useMyProfile, useNotifications } from "../state/queries";
import { registerChatNavigator } from "../state/realtime";
import { useTheme } from "../theme/ThemeProvider";
import { ErrorState, LoadingState } from "../ui";
import { OnboardingDoneContext } from "./onboardingGate";
import type { RootStackParamList, TabParamList } from "./types";

const Stack = createNativeStackNavigator<RootStackParamList>();
const Tabs = createBottomTabNavigator<TabParamList>();
export const navigationRef = createNavigationContainerRef<RootStackParamList>();

const TAB_ICONS: Record<keyof TabParamList, [keyof typeof Ionicons.glyphMap, keyof typeof Ionicons.glyphMap]> = {
  Discover: ["flame", "flame-outline"],
  Matches: ["chatbubbles", "chatbubbles-outline"],
  Activity: ["notifications", "notifications-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function MainTabs() {
  const theme = useTheme();
  const matches = useMatches();
  const notifications = useNotifications();
  const unreadMessages = (matches.data ?? []).reduce((sum, m) => sum + m.unreadCount, 0);
  const newMatches = (matches.data ?? []).filter((m) => !m.lastMessage).length;
  const matchesBadge = unreadMessages + newMatches;
  const unreadNotifications = notifications.data?.unreadCount ?? 0;

  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: theme.colors.primary,
        tabBarInactiveTintColor: theme.colors.textSubtle,
        tabBarStyle: { backgroundColor: theme.colors.surface, borderTopColor: theme.colors.border },
        tabBarLabelStyle: { fontSize: 11, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: theme.colors.primary, color: theme.colors.onPrimary },
        tabBarIcon: ({ focused, color, size }) => (
          <Ionicons color={color} name={TAB_ICONS[route.name][focused ? 0 : 1]} size={size} />
        )
      })}
    >
      <Tabs.Screen
        component={DiscoverScreen}
        name="Discover"
        options={{ title: "Découvrir", tabBarButtonTestID: "tab-discover" }}
      />
      <Tabs.Screen
        component={MatchesScreen}
        name="Matches"
        options={{
          title: "Matchs",
          tabBarBadge: matchesBadge > 0 ? matchesBadge : undefined,
          tabBarButtonTestID: "tab-matches"
        }}
      />
      <Tabs.Screen
        component={NotificationsScreen}
        name="Activity"
        options={{
          title: "Activité",
          tabBarBadge: unreadNotifications > 0 ? unreadNotifications : undefined,
          tabBarButtonTestID: "tab-activity"
        }}
      />
      <Tabs.Screen component={MeScreen} name="Me" options={{ title: "Profil", tabBarButtonTestID: "tab-me" }} />
    </Tabs.Navigator>
  );
}

function SignedInStack() {
  const profile = useMyProfile();
  // Stays true until the onboarding flow explicitly finishes, so completing
  // the photo step does not skip the location step.
  const [onboarding, setOnboarding] = useState<boolean | null>(null);
  const finish = useMemo(() => () => setOnboarding(false), []);

  useEffect(() => {
    if (profile.data && onboarding === null) {
      setOnboarding(!profile.data.complete);
    }
  }, [profile.data, onboarding]);

  useEffect(() => {
    registerChatNavigator((match) => {
      if (navigationRef.isReady()) navigationRef.navigate("Chat", { matchId: match.id });
    });
    return () => registerChatNavigator(null);
  }, []);

  if (profile.isLoading || (profile.data && onboarding === null)) {
    return <LoadingState label="Chargement de votre espace…" />;
  }
  if (profile.error || !profile.data) {
    return <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />;
  }
  const needsOnboarding = onboarding === true || !profile.data.complete;

  return (
    <OnboardingDoneContext.Provider value={finish}>
      <Stack.Navigator screenOptions={{ headerShown: false, animation: "slide_from_right" }}>
        {needsOnboarding ? (
          <Stack.Screen component={OnboardingScreen} name="Onboarding" />
        ) : (
          <>
            <Stack.Screen component={MainTabs} name="Main" />
            <Stack.Screen component={ChatScreen} name="Chat" />
            <Stack.Screen
              component={ProfileDetailScreen}
              name="ProfileDetail"
              options={{ animation: "slide_from_bottom" }}
            />
            <Stack.Screen component={EditProfileScreen} name="EditProfile" />
            <Stack.Screen component={SettingsScreen} name="Settings" />
            <Stack.Screen component={BlockedScreen} name="Blocked" />
          </>
        )}
      </Stack.Navigator>
    </OnboardingDoneContext.Provider>
  );
}

function SignedOutStack() {
  return (
    <Stack.Navigator screenOptions={{ headerShown: false }}>
      <Stack.Screen component={SignUpScreen} name="SignUp" />
      <Stack.Screen component={SignInScreen} name="SignIn" />
      <Stack.Screen component={ForgotPasswordScreen} name="ForgotPassword" />
    </Stack.Navigator>
  );
}

export function RootNavigator() {
  const theme = useTheme();
  const { status, retryBoot } = useAuth();
  const navTheme = useMemo(() => {
    const base = theme.dark ? DarkTheme : DefaultTheme;
    return {
      ...base,
      colors: {
        ...base.colors,
        background: theme.colors.background,
        card: theme.colors.surface,
        border: theme.colors.border,
        primary: theme.colors.primary,
        text: theme.colors.text,
        notification: theme.colors.primary
      }
    };
  }, [theme]);

  if (status === "booting") {
    return <LoadingState label="Ouverture d'Accord…" />;
  }
  if (status === "unreachable") {
    return <ErrorState message="Impossible de joindre le serveur. Vérifiez votre connexion." onRetry={retryBoot} />;
  }
  return (
    <NavigationContainer ref={navigationRef} theme={navTheme}>
      {status === "signedIn" ? <SignedInStack /> : <SignedOutStack />}
    </NavigationContainer>
  );
}
