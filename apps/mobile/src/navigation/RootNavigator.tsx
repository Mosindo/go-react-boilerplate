import React, { useEffect, useState } from "react";
import { View } from "react-native";
import { DarkTheme, DefaultTheme, NavigationContainer, type Theme as NavTheme } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../api/errors";
import { useBadges, useMyProfile } from "../hooks/queries";
import { useRealtime } from "../realtime/RealtimeProvider";
import { useSession } from "../session/SessionProvider";
import { useTheme } from "../theme";
import { Button, EmptyState, ErrorState, Loading } from "../ui";
import WelcomeScreen from "../screens/auth/WelcomeScreen";
import SignInScreen from "../screens/auth/SignInScreen";
import SignUpScreen from "../screens/auth/SignUpScreen";
import ForgotPasswordScreen from "../screens/auth/ForgotPasswordScreen";
import OnboardingScreen from "../screens/onboarding/OnboardingScreen";
import DiscoverScreen from "../screens/discover/DiscoverScreen";
import ProfileDetailScreen from "../screens/discover/ProfileDetailScreen";
import ReportScreen from "../screens/discover/ReportScreen";
import MatchesScreen from "../screens/matches/MatchesScreen";
import ChatScreen from "../screens/matches/ChatScreen";
import NotificationsScreen from "../screens/notifications/NotificationsScreen";
import MyProfileScreen from "../screens/profile/MyProfileScreen";
import EditProfileScreen from "../screens/profile/EditProfileScreen";
import PhotosScreen from "../screens/profile/PhotosScreen";
import PreferencesScreen from "../screens/profile/PreferencesScreen";
import SettingsScreen from "../screens/profile/SettingsScreen";
import BlockedUsersScreen from "../screens/profile/BlockedUsersScreen";
import ChangePasswordScreen from "../screens/profile/ChangePasswordScreen";
import DeleteAccountScreen from "../screens/profile/DeleteAccountScreen";
import type { AuthStackParamList, MainStackParamList, TabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const MainStack = createNativeStackNavigator<MainStackParamList>();
const Tabs = createBottomTabNavigator<TabParamList>();

const tabIcons: Record<keyof TabParamList, [keyof typeof Ionicons.glyphMap, keyof typeof Ionicons.glyphMap]> = {
  Discover: ["sparkles", "sparkles-outline"],
  Matches: ["chatbubbles", "chatbubbles-outline"],
  Activity: ["notifications", "notifications-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function MainTabs() {
  const { colors } = useTheme();
  const { connected } = useRealtime();
  const badges = useBadges(connected ? false : 20_000);
  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border },
        tabBarLabelStyle: { fontWeight: "600" },
        tabBarIcon: ({ focused, color, size }) => (
          <Ionicons name={tabIcons[route.name][focused ? 0 : 1]} color={color} size={size} />
        )
      })}
    >
      <Tabs.Screen
        name="Discover"
        component={DiscoverScreen}
        options={{ title: "Découvrir", tabBarButtonTestID: "tab-discover" }}
      />
      <Tabs.Screen
        name="Matches"
        component={MatchesScreen}
        options={{
          title: "Messages",
          tabBarButtonTestID: "tab-matches",
          tabBarBadge: badges.data?.unreadConversations || undefined,
          tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.onPrimary }
        }}
      />
      <Tabs.Screen
        name="Activity"
        component={NotificationsScreen}
        options={{
          title: "Activité",
          tabBarButtonTestID: "tab-activity",
          tabBarBadge: badges.data?.unreadNotifications || undefined,
          tabBarBadgeStyle: { backgroundColor: colors.accent, color: "#FFFFFF" }
        }}
      />
      <Tabs.Screen name="Me" component={MyProfileScreen} options={{ title: "Profil", tabBarButtonTestID: "tab-me" }} />
    </Tabs.Navigator>
  );
}

function SignedInNavigator() {
  const profile = useMyProfile();
  const { signOut } = useSession();
  // Onboarding stays on screen until the user finishes it, even once the
  // server already considers the profile complete (after the first photo).
  const [onboarding, setOnboarding] = useState<boolean | null>(null);
  useEffect(() => {
    if (profile.data && onboarding === null) {
      setOnboarding(!profile.data.complete);
    }
  }, [onboarding, profile.data]);
  if (profile.isPending) {
    return <Loading label="Chargement de votre profil…" />;
  }
  if (profile.isError) {
    return (
      <View style={{ flex: 1 }}>
        <ErrorState message={errorMessage(profile.error)} onRetry={() => profile.refetch()} />
        <Button label="Se déconnecter" variant="ghost" onPress={signOut} />
      </View>
    );
  }
  if (onboarding !== false || !profile.data.complete) {
    return <OnboardingScreen profile={profile.data} onDone={() => setOnboarding(false)} />;
  }
  return (
    <MainStack.Navigator screenOptions={{ headerShown: false }}>
      <MainStack.Screen name="Tabs" component={MainTabs} />
      <MainStack.Screen name="Chat" component={ChatScreen} />
      <MainStack.Screen name="ProfileDetail" component={ProfileDetailScreen} options={{ presentation: "modal" }} />
      <MainStack.Screen name="Report" component={ReportScreen} options={{ presentation: "modal" }} />
      <MainStack.Screen name="EditProfile" component={EditProfileScreen} />
      <MainStack.Screen name="Photos" component={PhotosScreen} />
      <MainStack.Screen name="Preferences" component={PreferencesScreen} />
      <MainStack.Screen name="Settings" component={SettingsScreen} />
      <MainStack.Screen name="BlockedUsers" component={BlockedUsersScreen} />
      <MainStack.Screen name="ChangePassword" component={ChangePasswordScreen} />
      <MainStack.Screen name="DeleteAccount" component={DeleteAccountScreen} />
    </MainStack.Navigator>
  );
}

export function RootNavigator() {
  const { status, retry } = useSession();
  const { dark, colors } = useTheme();
  const base = dark ? DarkTheme : DefaultTheme;
  const navTheme: NavTheme = {
    ...base,
    colors: {
      ...base.colors,
      background: colors.background,
      card: colors.surface,
      border: colors.border,
      primary: colors.primary,
      text: colors.text,
      notification: colors.primary
    }
  };

  if (status === "booting") {
    return <Loading />;
  }
  if (status === "offline") {
    return (
      <EmptyState
        icon="cloud-offline-outline"
        title="Serveur injoignable"
        body="Vérifiez votre connexion puis réessayez."
        actionLabel="Réessayer"
        onAction={retry}
      />
    );
  }

  return (
    <NavigationContainer theme={navTheme}>
      {status === "signedIn" ? (
        <SignedInNavigator />
      ) : (
        <AuthStack.Navigator screenOptions={{ headerShown: false }}>
          <AuthStack.Screen name="Welcome" component={WelcomeScreen} />
          <AuthStack.Screen name="SignIn" component={SignInScreen} />
          <AuthStack.Screen name="SignUp" component={SignUpScreen} />
          <AuthStack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
        </AuthStack.Navigator>
      )}
    </NavigationContainer>
  );
}
