import React, { useMemo } from "react";
import { DarkTheme, DefaultTheme, NavigationContainer, type Theme as NavTheme } from "@react-navigation/native";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { useQuery } from "@tanstack/react-query";
import { Ionicons } from "@expo/vector-icons";
import { notificationsApi } from "../api/endpoints";
import { ForgotPasswordScreen } from "../features/auth/ForgotPasswordScreen";
import { SignInScreen } from "../features/auth/SignInScreen";
import { SignUpScreen } from "../features/auth/SignUpScreen";
import { WelcomeScreen } from "../features/auth/WelcomeScreen";
import { DiscoverScreen } from "../features/discovery/DiscoverScreen";
import { ProfileDetailScreen } from "../features/discovery/ProfileDetailScreen";
import { ChatScreen } from "../features/matches/ChatScreen";
import { useMatches } from "../features/matches/hooks";
import { MatchesScreen } from "../features/matches/MatchesScreen";
import { NotificationsScreen } from "../features/notifications/NotificationsScreen";
import { OnboardingScreen } from "../features/onboarding/OnboardingScreen";
import { AccountScreen } from "../features/profile/AccountScreen";
import { EditPhotosScreen } from "../features/profile/EditPhotosScreen";
import { EditProfileScreen } from "../features/profile/EditProfileScreen";
import { MyProfileScreen } from "../features/profile/MyProfileScreen";
import { PreferencesScreen } from "../features/profile/PreferencesScreen";
import { SettingsScreen } from "../features/profile/SettingsScreen";
import { BlockedUsersScreen } from "../features/safety/BlockedUsersScreen";
import { useAuth } from "../state/AuthProvider";
import { useOnboardingActive } from "../state/onboarding";
import { queryKeys } from "../state/queryClient";
import { RealtimeProvider } from "../state/RealtimeProvider";
import { useTheme } from "../theme";
import { ErrorState, Loading } from "../ui";
import { navigationRef } from "./navigationRef";
import type { AuthStackParamList, RootStackParamList, TabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const RootStack = createNativeStackNavigator<RootStackParamList>();
const Tabs = createBottomTabNavigator<TabParamList>();

function TabsNavigator() {
  const { colors } = useTheme();
  const matches = useMatches();
  const unreadMessages = (matches.data?.pages.flat() ?? []).reduce((sum, m) => sum + m.unreadCount, 0);
  const unreadNotifications = useQuery({ queryKey: queryKeys.unreadNotifications, queryFn: notificationsApi.unreadCount, refetchInterval: 120_000 });

  const icon = (name: keyof typeof Ionicons.glyphMap) =>
    function TabIcon({ color, size }: { color: string; size: number }) {
      return <Ionicons color={color} name={name} size={size} />;
    };

  return (
    <Tabs.Navigator
      screenOptions={{
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border, height: 64, paddingTop: 6, paddingBottom: 8, position: "absolute" },
        tabBarLabelStyle: { fontSize: 11, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.onPrimary, fontSize: 10 }
      }}
    >
      <Tabs.Screen component={DiscoverScreen} name="Discover" options={{ title: "Découvrir", tabBarIcon: icon("flame-outline") }} />
      <Tabs.Screen
        component={MatchesScreen}
        name="Matches"
        options={{ title: "Matchs", tabBarIcon: icon("chatbubbles-outline"), tabBarBadge: unreadMessages > 0 ? unreadMessages : undefined }}
      />
      <Tabs.Screen
        component={NotificationsScreen}
        name="Notifications"
        options={{ title: "Activité", tabBarIcon: icon("notifications-outline"), tabBarBadge: unreadNotifications.data ? unreadNotifications.data : undefined }}
      />
      <Tabs.Screen component={MyProfileScreen} name="MyProfile" options={{ title: "Profil", tabBarIcon: icon("person-outline") }} />
    </Tabs.Navigator>
  );
}

function MainNavigator() {
  return (
    <RootStack.Navigator screenOptions={{ headerShown: false }}>
      <RootStack.Screen component={TabsNavigator} name="Tabs" />
      <RootStack.Screen component={ProfileDetailScreen} name="ProfileDetail" options={{ presentation: "modal" }} />
      <RootStack.Screen component={ChatScreen} name="Chat" />
      <RootStack.Screen component={EditProfileScreen} name="EditProfile" />
      <RootStack.Screen component={EditPhotosScreen} name="EditPhotos" />
      <RootStack.Screen component={PreferencesScreen} name="Preferences" />
      <RootStack.Screen component={SettingsScreen} name="Settings" />
      <RootStack.Screen component={BlockedUsersScreen} name="BlockedUsers" />
      <RootStack.Screen component={AccountScreen} name="Account" />
    </RootStack.Navigator>
  );
}

function AuthNavigator() {
  return (
    <AuthStack.Navigator screenOptions={{ headerShown: false }}>
      <AuthStack.Screen component={WelcomeScreen} name="Welcome" />
      <AuthStack.Screen component={SignInScreen} name="SignIn" />
      <AuthStack.Screen component={SignUpScreen} name="SignUp" />
      <AuthStack.Screen component={ForgotPasswordScreen} name="ForgotPassword" />
    </AuthStack.Navigator>
  );
}

export function RootNavigator() {
  const { status, me, refreshMe } = useAuth();
  const onboardingActive = useOnboardingActive();
  const theme = useTheme();

  const navTheme = useMemo<NavTheme>(() => {
    const base = theme.dark ? DarkTheme : DefaultTheme;
    return {
      ...base,
      colors: { ...base.colors, background: theme.colors.background, card: theme.colors.surface, border: theme.colors.border, primary: theme.colors.primary, text: theme.colors.text, notification: theme.colors.primary }
    };
  }, [theme]);

  let content: React.ReactNode;
  if (status === "booting") {
    content = <Loading />;
  } else if (status === "signedOut") {
    content = <AuthNavigator />;
  } else if (!me) {
    content = <ErrorState message="Impossible de charger votre compte. Vérifiez votre connexion." onRetry={() => void refreshMe()} />;
  } else if (!me.profileComplete || onboardingActive) {
    content = <OnboardingScreen />;
  } else {
    content = (
      <RealtimeProvider userId={me.id}>
        <MainNavigator />
      </RealtimeProvider>
    );
  }

  return (
    <NavigationContainer ref={navigationRef} theme={navTheme}>
      {content}
    </NavigationContainer>
  );
}
