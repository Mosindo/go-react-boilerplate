import React, { useEffect, useMemo, useState } from "react";
import { DarkTheme, DefaultTheme, NavigationContainer, type Theme as NavTheme } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { useTheme } from "../theme";
import { Icon, type IconName } from "../ui";
import { useSession, useSessionHydrated } from "../state/session";
import { useLikesReceived, useMatches } from "../state/matching";
import { useMyProfile } from "../state/profile";
import { ErrorState, LoadingState, Screen } from "../ui";
import { errorMessage } from "../api/client";
import { navigationRef } from "./navigationRef";
import type { AppStackParamList, AuthStackParamList, MainTabParamList } from "./types";
import WelcomeScreen from "../features/auth/WelcomeScreen";
import SignInScreen from "../features/auth/SignInScreen";
import SignUpScreen from "../features/auth/SignUpScreen";
import ForgotPasswordScreen from "../features/auth/ForgotPasswordScreen";
import OnboardingScreen from "../features/onboarding/OnboardingScreen";
import DiscoverScreen from "../features/discover/DiscoverScreen";
import LikesScreen from "../features/likes/LikesScreen";
import MatchesScreen from "../features/matches/MatchesScreen";
import ChatScreen from "../features/chat/ChatScreen";
import MyProfileScreen from "../features/profile/MyProfileScreen";
import ProfileViewScreen from "../features/profile/ProfileViewScreen";
import ProfilePreviewScreen from "../features/profile/ProfilePreviewScreen";
import EditProfileScreen from "../features/profile/EditProfileScreen";
import PreferencesScreen from "../features/settings/PreferencesScreen";
import SettingsScreen from "../features/settings/SettingsScreen";
import BlockedUsersScreen from "../features/settings/BlockedUsersScreen";
import NotificationsScreen from "../features/notifications/NotificationsScreen";
import { MatchCelebration } from "../features/discover/MatchCelebration";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const AppStack = createNativeStackNavigator<AppStackParamList>();
const Tabs = createBottomTabNavigator<MainTabParamList>();

const tabIcons: Record<keyof MainTabParamList, [IconName, IconName]> = {
  Discover: ["compass", "compass-outline"],
  Likes: ["heart", "heart-outline"],
  Matches: ["chatbubbles", "chatbubbles-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function MainTabs() {
  const { colors } = useTheme();
  const insets = useSafeAreaInsets();
  const likes = useLikesReceived();
  const matches = useMatches();
  const unread = (matches.data?.pages ?? []).flat().reduce((sum, m) => sum + m.unreadCount, 0);
  const likesCount = likes.data?.length ?? 0;

  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.accent,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: {
          backgroundColor: colors.surface,
          borderTopColor: colors.border,
          height: 60 + insets.bottom,
          paddingTop: 6
        },
        tabBarLabelStyle: { fontSize: 12, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: colors.accent, color: colors.textOnAccent, fontSize: 11 },
        tabBarIcon: ({ focused, color, size }) => (
          <Icon name={tabIcons[route.name][focused ? 0 : 1]} color={color} size={size} />
        ),
        tabBarButtonTestID: `tab-${route.name}`
      })}
    >
      <Tabs.Screen name="Discover" component={DiscoverScreen} options={{ title: "Découvrir" }} />
      <Tabs.Screen
        name="Likes"
        component={LikesScreen}
        options={{ title: "J'aime", tabBarBadge: likesCount > 0 ? likesCount : undefined }}
      />
      <Tabs.Screen
        name="Matches"
        component={MatchesScreen}
        options={{ title: "Messages", tabBarBadge: unread > 0 ? unread : undefined }}
      />
      <Tabs.Screen name="Me" component={MyProfileScreen} options={{ title: "Profil" }} />
    </Tabs.Navigator>
  );
}

function SignedInNavigator() {
  const profile = useMyProfile();
  // Decided once from the first profile load: an incomplete profile goes
  // through onboarding until the user finishes it, even if the profile
  // becomes technically complete midway (e.g. after the first photo).
  const [onboarding, setOnboarding] = useState<boolean | null>(null);
  const isComplete = profile.data?.completion.isComplete;
  useEffect(() => {
    if (onboarding === null && isComplete !== undefined) setOnboarding(!isComplete);
  }, [isComplete, onboarding]);

  if (profile.isPending || (onboarding === null && !profile.isError)) {
    return (
      <Screen>
        <LoadingState label="Chargement de votre profil…" />
      </Screen>
    );
  }
  if (profile.isError) {
    return (
      <Screen>
        <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />
      </Screen>
    );
  }
  if (onboarding || !profile.data.completion.isComplete) {
    return <OnboardingScreen onDone={() => setOnboarding(false)} />;
  }
  return (
    <>
      <AppStack.Navigator screenOptions={{ headerShown: false, animation: "slide_from_right" }}>
        <AppStack.Screen name="Tabs" component={MainTabs} />
        <AppStack.Screen name="Chat" component={ChatScreen} />
        <AppStack.Screen name="ProfileView" component={ProfileViewScreen} options={{ animation: "slide_from_bottom" }} />
        <AppStack.Screen name="ProfilePreview" component={ProfilePreviewScreen} options={{ animation: "slide_from_bottom" }} />
        <AppStack.Screen name="EditProfile" component={EditProfileScreen} />
        <AppStack.Screen name="Preferences" component={PreferencesScreen} />
        <AppStack.Screen name="Settings" component={SettingsScreen} />
        <AppStack.Screen name="Notifications" component={NotificationsScreen} />
        <AppStack.Screen name="BlockedUsers" component={BlockedUsersScreen} />
      </AppStack.Navigator>
      <MatchCelebration />
    </>
  );
}

function SignedOutNavigator() {
  return (
    <AuthStack.Navigator screenOptions={{ headerShown: false, animation: "slide_from_right" }}>
      <AuthStack.Screen name="Welcome" component={WelcomeScreen} />
      <AuthStack.Screen name="SignIn" component={SignInScreen} />
      <AuthStack.Screen name="SignUp" component={SignUpScreen} />
      <AuthStack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
    </AuthStack.Navigator>
  );
}

export function RootNavigator() {
  const theme = useTheme();
  const hydrated = useSessionHydrated();
  const session = useSession();

  const navTheme = useMemo<NavTheme>(() => {
    const base = theme.dark ? DarkTheme : DefaultTheme;
    return {
      ...base,
      colors: {
        ...base.colors,
        primary: theme.colors.accent,
        background: theme.colors.background,
        card: theme.colors.surface,
        text: theme.colors.text,
        border: theme.colors.border,
        notification: theme.colors.accent
      }
    };
  }, [theme]);

  if (!hydrated) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }

  return (
    <NavigationContainer ref={navigationRef} theme={navTheme}>
      {session ? <SignedInNavigator key={session.user.id} /> : <SignedOutNavigator />}
    </NavigationContainer>
  );
}
