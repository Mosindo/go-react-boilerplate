import React from "react";
import { DarkTheme, NavigationContainer, type Theme } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { Ionicons } from "@expo/vector-icons";
import { useMyProfile, useUnreadCounts } from "../hooks/queries";
import { useAuth } from "../hooks/useAuth";
import { RealtimeProvider } from "../realtime/RealtimeProvider";
import ForgotPasswordScreen from "../screens/auth/ForgotPasswordScreen";
import LoginScreen from "../screens/auth/LoginScreen";
import RegisterScreen from "../screens/auth/RegisterScreen";
import WelcomeScreen from "../screens/auth/WelcomeScreen";
import ChatScreen from "../screens/chat/ChatScreen";
import MatchesScreen from "../screens/chat/MatchesScreen";
import DiscoverScreen from "../screens/discover/DiscoverScreen";
import ProfileDetailScreen from "../screens/discover/ProfileDetailScreen";
import NotificationsScreen from "../screens/notifications/NotificationsScreen";
import OnboardingScreen from "../screens/onboarding/OnboardingScreen";
import BlockedScreen from "../screens/profile/BlockedScreen";
import ChangePasswordScreen from "../screens/profile/ChangePasswordScreen";
import DeleteAccountScreen from "../screens/profile/DeleteAccountScreen";
import EditPhotosScreen from "../screens/profile/EditPhotosScreen";
import EditProfileScreen from "../screens/profile/EditProfileScreen";
import MeScreen from "../screens/profile/MeScreen";
import PreferencesScreen from "../screens/profile/PreferencesScreen";
import SettingsScreen from "../screens/profile/SettingsScreen";
import ReportScreen from "../screens/safety/ReportScreen";
import { colors } from "../theme/tokens";
import { ErrorState, LoadingState } from "../ui";
import { errorMessage } from "../api/client";
import { OnboardingGateProvider, useOnboardingGate } from "./OnboardingGate";
import type { RootStackParamList, TabParamList } from "./types";

const Stack = createNativeStackNavigator<RootStackParamList>();
const Tab = createBottomTabNavigator<TabParamList>();

const theme: Theme = {
  ...DarkTheme,
  colors: {
    ...DarkTheme.colors,
    background: colors.background,
    card: colors.surface,
    border: colors.border,
    primary: colors.accent,
    text: colors.text,
    notification: colors.accent
  }
};

const TAB_ICONS: Record<
  keyof TabParamList,
  [React.ComponentProps<typeof Ionicons>["name"], React.ComponentProps<typeof Ionicons>["name"]]
> = {
  Discover: ["flame", "flame-outline"],
  Matches: ["chatbubbles", "chatbubbles-outline"],
  Notifications: ["notifications", "notifications-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function Tabs() {
  const unread = useUnreadCounts();
  return (
    <Tab.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.accent,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border },
        tabBarLabelStyle: { fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: colors.accent, color: colors.accentText },
        tabBarIcon: ({ focused, color, size }) => (
          <Ionicons name={TAB_ICONS[route.name][focused ? 0 : 1]} size={size} color={color} />
        ),
        tabBarTestID: `tab-${route.name}`
      })}
    >
      <Tab.Screen name="Discover" component={DiscoverScreen} options={{ title: "Découvrir" }} />
      <Tab.Screen
        name="Matches"
        component={MatchesScreen}
        options={{ title: "Matchs", tabBarBadge: unread.messages > 0 ? unread.messages : undefined }}
      />
      <Tab.Screen
        name="Notifications"
        component={NotificationsScreen}
        options={{ title: "Activité", tabBarBadge: unread.notifications > 0 ? unread.notifications : undefined }}
      />
      <Tab.Screen name="Me" component={MeScreen} options={{ title: "Profil" }} />
    </Tab.Navigator>
  );
}

function SignedInStack() {
  const profile = useMyProfile();
  const gate = useOnboardingGate();

  if (profile.isLoading) {
    return <LoadingState label="Chargement de votre profil…" />;
  }
  if (!profile.data) {
    return <ErrorState message={errorMessage(profile.error)} onRetry={() => profile.refetch()} />;
  }
  const onboarding = !profile.data.onboarding.complete || gate.inProgress;

  return (
    <Stack.Navigator screenOptions={{ headerShown: false, contentStyle: { backgroundColor: colors.background } }}>
      {onboarding ? (
        <Stack.Screen name="Onboarding" component={OnboardingScreen} />
      ) : (
        <>
          <Stack.Screen name="Tabs" component={Tabs} />
          <Stack.Screen name="Chat" component={ChatScreen} />
          <Stack.Screen name="ProfileDetail" component={ProfileDetailScreen} options={{ presentation: "modal" }} />
          <Stack.Screen name="EditProfile" component={EditProfileScreen} />
          <Stack.Screen name="EditPhotos" component={EditPhotosScreen} />
          <Stack.Screen name="Preferences" component={PreferencesScreen} />
          <Stack.Screen name="Settings" component={SettingsScreen} />
          <Stack.Screen name="Blocked" component={BlockedScreen} />
          <Stack.Screen name="ChangePassword" component={ChangePasswordScreen} />
          <Stack.Screen name="DeleteAccount" component={DeleteAccountScreen} />
          <Stack.Screen name="Report" component={ReportScreen} options={{ presentation: "modal" }} />
        </>
      )}
    </Stack.Navigator>
  );
}

function SignedIn() {
  const profile = useMyProfile();
  return (
    <OnboardingGateProvider complete={profile.data?.onboarding.complete}>
      <RealtimeProvider>
        <SignedInStack />
      </RealtimeProvider>
    </OnboardingGateProvider>
  );
}

export function RootNavigator() {
  const { status, user, retry } = useAuth();
  if (status === "booting") {
    return <LoadingState label="Braise s'allume…" />;
  }
  if (status === "offline") {
    return <ErrorState message="Impossible de joindre Braise. Vérifiez votre connexion." onRetry={retry} />;
  }
  return (
    <NavigationContainer theme={theme}>
      {status === "signedIn" ? (
        <SignedIn key={user?.id} />
      ) : (
        <Stack.Navigator screenOptions={{ headerShown: false, contentStyle: { backgroundColor: colors.background } }}>
          <Stack.Screen name="Welcome" component={WelcomeScreen} />
          <Stack.Screen name="Login" component={LoginScreen} />
          <Stack.Screen name="Register" component={RegisterScreen} />
          <Stack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
        </Stack.Navigator>
      )}
    </NavigationContainer>
  );
}
