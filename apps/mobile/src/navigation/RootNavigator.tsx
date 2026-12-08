import React, { useEffect, useState } from "react";
import { DarkTheme, DefaultTheme, NavigationContainer, createNavigationContainerRef } from "@react-navigation/native";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../api/client";
import { useMatches, useMyProfile, useUnreadNotifications } from "../api/hooks";
import { useAuth } from "../auth/AuthProvider";
import { MatchModal } from "../components/MatchModal";
import { RealtimeProvider } from "../realtime/RealtimeProvider";
import { ActivityScreen } from "../screens/activity/ActivityScreen";
import { ForgotPasswordScreen } from "../screens/auth/ForgotPasswordScreen";
import { SignInScreen } from "../screens/auth/SignInScreen";
import { SignUpScreen } from "../screens/auth/SignUpScreen";
import { WelcomeScreen } from "../screens/auth/WelcomeScreen";
import { DiscoverScreen } from "../screens/discover/DiscoverScreen";
import { ProfileDetailScreen } from "../screens/discover/ProfileDetailScreen";
import { ChatScreen } from "../screens/matches/ChatScreen";
import { MatchesScreen } from "../screens/matches/MatchesScreen";
import { OnboardingScreen } from "../screens/onboarding/OnboardingScreen";
import { AccountScreen } from "../screens/profile/AccountScreen";
import { EditPhotosScreen } from "../screens/profile/EditPhotosScreen";
import { EditProfileScreen } from "../screens/profile/EditProfileScreen";
import { MeScreen } from "../screens/profile/MeScreen";
import { PreferencesScreen } from "../screens/profile/PreferencesScreen";
import { PrivacyScreen } from "../screens/profile/PrivacyScreen";
import { useTheme } from "../theme/ThemeProvider";
import { ErrorState, LoadingState } from "../ui";
import type { AppStackParamList, AuthStackParamList, MainTabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const AppStack = createNativeStackNavigator<AppStackParamList>();
const Tabs = createBottomTabNavigator<MainTabParamList>();
const navigationRef = createNavigationContainerRef<AppStackParamList>();

const tabIcons: Record<keyof MainTabParamList, [keyof typeof Ionicons.glyphMap, keyof typeof Ionicons.glyphMap]> = {
  Discover: ["flame", "flame-outline"],
  Matches: ["chatbubbles", "chatbubbles-outline"],
  Activity: ["notifications", "notifications-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function MainTabs() {
  const t = useTheme();
  const unread = useUnreadNotifications();
  const matches = useMatches();
  const unreadMessages = (matches.data?.pages ?? []).flatMap((p) => p.matches).reduce((n, m) => n + m.unreadCount, 0);
  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: t.colors.primary,
        tabBarInactiveTintColor: t.colors.textSubtle,
        tabBarStyle: { backgroundColor: t.colors.surface, borderTopColor: t.colors.border },
        tabBarLabelStyle: { fontSize: 12, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: t.colors.primary, color: t.colors.onPrimary },
        tabBarIcon: ({ focused, color, size }) => <Ionicons name={tabIcons[route.name][focused ? 0 : 1]} size={size} color={color} />
      })}
    >
      <Tabs.Screen name="Discover" component={DiscoverScreen} />
      <Tabs.Screen
        name="Matches"
        component={MatchesScreen}
        options={{ tabBarBadge: unreadMessages > 0 ? unreadMessages : undefined, tabBarTestID: "tab-matches" }}
      />
      <Tabs.Screen
        name="Activity"
        component={ActivityScreen}
        options={{ tabBarBadge: unread.data ? unread.data : undefined, tabBarTestID: "tab-activity" }}
      />
      <Tabs.Screen name="Me" component={MeScreen} options={{ title: "Profile", tabBarTestID: "tab-me" }} />
    </Tabs.Navigator>
  );
}

function SignedInApp() {
  const t = useTheme();
  const profile = useMyProfile();
  // Onboarding is decided once, when the profile first loads, so that finishing
  // a step (e.g. adding the first photo) does not yank the user out of the flow.
  const [onboarding, setOnboarding] = useState<boolean | null>(null);

  useEffect(() => {
    if (profile.data && onboarding === null) {
      setOnboarding(!profile.data.isComplete);
    }
  }, [onboarding, profile.data]);

  if (profile.isError && !profile.data) {
    return <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />;
  }
  if (!profile.data || onboarding === null) {
    return <LoadingState label="Loading your profile…" />;
  }
  if (onboarding) {
    return <OnboardingScreen profile={profile.data} onFinish={() => setOnboarding(false)} />;
  }

  return (
    <RealtimeProvider>
      <AppStack.Navigator
        screenOptions={{
          headerTintColor: t.colors.text,
          headerStyle: { backgroundColor: t.colors.background },
          headerShadowVisible: false,
          headerBackTitle: "Back",
          contentStyle: { backgroundColor: t.colors.background }
        }}
      >
        <AppStack.Screen name="Tabs" component={MainTabs} options={{ headerShown: false }} />
        <AppStack.Screen name="Chat" component={ChatScreen} options={{ headerShown: false }} />
        <AppStack.Screen name="ProfileDetail" component={ProfileDetailScreen} options={{ headerShown: false, presentation: "modal" }} />
        <AppStack.Screen name="EditProfile" component={EditProfileScreen} options={{ title: "Edit profile" }} />
        <AppStack.Screen name="EditPhotos" component={EditPhotosScreen} options={{ title: "Photos" }} />
        <AppStack.Screen name="Preferences" component={PreferencesScreen} options={{ title: "Discovery preferences" }} />
        <AppStack.Screen name="Privacy" component={PrivacyScreen} options={{ title: "Privacy & safety" }} />
        <AppStack.Screen name="Account" component={AccountScreen} options={{ title: "Account" }} />
      </AppStack.Navigator>
      <MatchModal
        onOpenChat={(match) => {
          if (navigationRef.isReady()) {
            navigationRef.navigate("Chat", { matchId: match.id });
          }
        }}
      />
    </RealtimeProvider>
  );
}

function SignedOutApp() {
  const t = useTheme();
  return (
    <AuthStack.Navigator
      screenOptions={{
        headerTintColor: t.colors.text,
        headerStyle: { backgroundColor: t.colors.background },
        headerShadowVisible: false,
        headerTitle: "",
        headerBackTitle: "Back",
        contentStyle: { backgroundColor: t.colors.background }
      }}
    >
      <AuthStack.Screen name="Welcome" component={WelcomeScreen} options={{ headerShown: false }} />
      <AuthStack.Screen name="SignIn" component={SignInScreen} />
      <AuthStack.Screen name="SignUp" component={SignUpScreen} />
      <AuthStack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
    </AuthStack.Navigator>
  );
}

export function RootNavigator() {
  const t = useTheme();
  const { status } = useAuth();
  const base = t.dark ? DarkTheme : DefaultTheme;
  const navTheme = {
    ...base,
    colors: {
      ...base.colors,
      primary: t.colors.primary,
      background: t.colors.background,
      card: t.colors.surface,
      text: t.colors.text,
      border: t.colors.border,
      notification: t.colors.primary
    }
  };

  if (status === "booting") {
    return <LoadingState />;
  }
  return (
    <NavigationContainer ref={navigationRef} theme={navTheme}>
      {status === "signedIn" ? <SignedInApp /> : <SignedOutApp />}
    </NavigationContainer>
  );
}
