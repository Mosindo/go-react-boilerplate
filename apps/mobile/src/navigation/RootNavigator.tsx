import React from "react";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import { RealtimeProvider } from "../realtime/RealtimeProvider";
import { useAuth } from "../state/auth";
import { totalUnreadMessages, useMatches, useMyProfile, useUnreadNotifications } from "../state/queries";
import ActivityScreen from "../screens/activity/ActivityScreen";
import ForgotPasswordScreen from "../screens/auth/ForgotPasswordScreen";
import LoginScreen from "../screens/auth/LoginScreen";
import RegisterScreen from "../screens/auth/RegisterScreen";
import WelcomeScreen from "../screens/auth/WelcomeScreen";
import ChatScreen from "../screens/chat/ChatScreen";
import DiscoverScreen from "../screens/discover/DiscoverScreen";
import MatchesScreen from "../screens/matches/MatchesScreen";
import OnboardingScreen from "../screens/onboarding/OnboardingScreen";
import EditProfileScreen from "../screens/profile/EditProfileScreen";
import MyProfileScreen from "../screens/profile/MyProfileScreen";
import ProfileDetailScreen from "../screens/profile/ProfileDetailScreen";
import BlockedUsersScreen from "../screens/settings/BlockedUsersScreen";
import ChangePasswordScreen from "../screens/settings/ChangePasswordScreen";
import DeleteAccountScreen from "../screens/settings/DeleteAccountScreen";
import PreferencesScreen from "../screens/settings/PreferencesScreen";
import SettingsScreen from "../screens/settings/SettingsScreen";
import { ErrorState, LoadingState, Screen, colors } from "../ui";
import { stackScreenOptions } from "./theme";
import type { AppStackParamList, AuthStackParamList, TabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const AppStack = createNativeStackNavigator<AppStackParamList>();
const Tabs = createBottomTabNavigator<TabParamList>();

type IconName = React.ComponentProps<typeof Ionicons>["name"];
const tabIcons: Record<keyof TabParamList, [IconName, IconName]> = {
  Discover: ["flame", "flame-outline"],
  Matches: ["chatbubbles", "chatbubbles-outline"],
  Activity: ["notifications", "notifications-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function MainTabs() {
  const matches = useMatches();
  const unreadNotifications = useUnreadNotifications(true);
  const unreadMessages = totalUnreadMessages(matches.data);
  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: { backgroundColor: colors.backgroundElevated, borderTopColor: colors.border },
        tabBarLabelStyle: { fontSize: 12, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.onPrimary },
        tabBarIcon: ({ focused, color, size }) => <Ionicons name={tabIcons[route.name][focused ? 0 : 1]} color={color} size={size} />
      })}
    >
      <Tabs.Screen name="Discover" component={DiscoverScreen} options={{ title: "Découvrir", tabBarTestID: "tab-discover" }} />
      <Tabs.Screen
        name="Matches"
        component={MatchesScreen}
        options={{ title: "Matchs", tabBarBadge: unreadMessages > 0 ? unreadMessages : undefined, tabBarTestID: "tab-matches" }}
      />
      <Tabs.Screen
        name="Activity"
        component={ActivityScreen}
        options={{
          title: "Activité",
          tabBarBadge: unreadNotifications.data ? unreadNotifications.data : undefined,
          tabBarTestID: "tab-activity"
        }}
      />
      <Tabs.Screen name="Me" component={MyProfileScreen} options={{ title: "Profil", tabBarTestID: "tab-me" }} />
    </Tabs.Navigator>
  );
}

function SignedInApp() {
  const profile = useMyProfile();
  if (profile.isLoading) {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (profile.isError || !profile.data) {
    return (
      <Screen>
        <ErrorState onRetry={() => void profile.refetch()} />
      </Screen>
    );
  }
  if (!profile.data.isComplete) {
    return <OnboardingScreen profile={profile.data} />;
  }
  return (
    <RealtimeProvider>
      <AppStack.Navigator screenOptions={stackScreenOptions}>
        <AppStack.Screen name="Tabs" component={MainTabs} options={{ headerShown: false }} />
        <AppStack.Screen name="Chat" component={ChatScreen} />
        <AppStack.Screen name="ProfileDetail" component={ProfileDetailScreen} options={{ title: "Profil" }} />
        <AppStack.Screen name="EditProfile" component={EditProfileScreen} options={{ title: "Modifier mon profil" }} />
        <AppStack.Screen name="Preferences" component={PreferencesScreen} options={{ title: "Critères et confidentialité" }} />
        <AppStack.Screen name="Settings" component={SettingsScreen} options={{ title: "Compte et sécurité" }} />
        <AppStack.Screen name="BlockedUsers" component={BlockedUsersScreen} options={{ title: "Personnes bloquées" }} />
        <AppStack.Screen name="ChangePassword" component={ChangePasswordScreen} options={{ title: "Mot de passe" }} />
        <AppStack.Screen name="DeleteAccount" component={DeleteAccountScreen} options={{ title: "Supprimer mon compte" }} />
      </AppStack.Navigator>
    </RealtimeProvider>
  );
}

export function RootNavigator() {
  const { status } = useAuth();
  if (status === "booting") {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }
  if (status === "signedOut") {
    return (
      <AuthStack.Navigator screenOptions={stackScreenOptions}>
        <AuthStack.Screen name="Welcome" component={WelcomeScreen} options={{ headerShown: false }} />
        <AuthStack.Screen name="Login" component={LoginScreen} options={{ title: "Connexion" }} />
        <AuthStack.Screen name="Register" component={RegisterScreen} options={{ title: "Inscription" }} />
        <AuthStack.Screen name="ForgotPassword" component={ForgotPasswordScreen} options={{ title: "Mot de passe oublié" }} />
      </AuthStack.Navigator>
    );
  }
  return <SignedInApp />;
}
