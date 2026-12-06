import React from "react";
import { DarkTheme, DefaultTheme, NavigationContainer, type Theme } from "@react-navigation/native";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../api/client";
import { useAuth } from "../auth/AuthProvider";
import { ForgotPasswordScreen } from "../features/auth/ForgotPasswordScreen";
import { SignInScreen } from "../features/auth/SignInScreen";
import { SignUpScreen } from "../features/auth/SignUpScreen";
import { WelcomeScreen } from "../features/auth/WelcomeScreen";
import { ChatScreen } from "../features/chat/ChatScreen";
import { DiscoverScreen } from "../features/discover/DiscoverScreen";
import { MatchesScreen } from "../features/matches/MatchesScreen";
import { NotificationsScreen } from "../features/notifications/NotificationsScreen";
import { OnboardingScreen } from "../features/onboarding/OnboardingScreen";
import { EditProfileScreen } from "../features/profile/EditProfileScreen";
import { MeScreen } from "../features/profile/MeScreen";
import { PhotosScreen } from "../features/profile/PhotosScreen";
import { PreferencesScreen } from "../features/profile/PreferencesScreen";
import { ProfileDetailScreen } from "../features/profile/ProfileDetailScreen";
import { BlockedScreen } from "../features/settings/BlockedScreen";
import { ChangePasswordScreen } from "../features/settings/ChangePasswordScreen";
import { DeleteAccountScreen } from "../features/settings/DeleteAccountScreen";
import { SettingsScreen } from "../features/settings/SettingsScreen";
import { unreadConversations, useConversations, useMyProfile, useNotifications } from "../hooks/queries";
import { useTheme } from "../theme";
import { ErrorState, LoadingState, Screen } from "../ui";
import type { AppStackParamList, AuthStackParamList, MainTabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const AppStack = createNativeStackNavigator<AppStackParamList>();
const Tabs = createBottomTabNavigator<MainTabParamList>();

const TAB_ICONS: Record<keyof MainTabParamList, [keyof typeof Ionicons.glyphMap, keyof typeof Ionicons.glyphMap]> = {
  Discover: ["flame", "flame-outline"],
  Matches: ["chatbubbles", "chatbubbles-outline"],
  Activity: ["notifications", "notifications-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function MainTabs() {
  const { colors } = useTheme();
  const conversations = useConversations();
  const notifications = useNotifications();
  const unreadChats = unreadConversations(conversations.data);
  const unreadNotifications = notifications.data?.pages[0]?.unreadCount ?? 0;

  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border },
        tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.onPrimary, fontWeight: "700" },
        tabBarIcon: ({ focused, color, size }) => (
          <Ionicons name={TAB_ICONS[route.name][focused ? 0 : 1]} size={size} color={color} />
        )
      })}
    >
      <Tabs.Screen name="Discover" component={DiscoverScreen} options={{ title: "Découvrir", tabBarTestID: "tab-discover" }} />
      <Tabs.Screen
        name="Matches"
        component={MatchesScreen}
        options={{ title: "Messages", tabBarBadge: unreadChats > 0 ? unreadChats : undefined, tabBarTestID: "tab-matches" }}
      />
      <Tabs.Screen
        name="Activity"
        component={NotificationsScreen}
        options={{
          title: "Activité",
          tabBarBadge: unreadNotifications > 0 ? unreadNotifications : undefined,
          tabBarTestID: "tab-activity"
        }}
      />
      <Tabs.Screen name="Me" component={MeScreen} options={{ title: "Profil", tabBarTestID: "tab-me" }} />
    </Tabs.Navigator>
  );
}

function SignedInNavigator() {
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
        <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />
      </Screen>
    );
  }
  if (!profile.data.isComplete) {
    return <OnboardingScreen existing={profile.data.profile} />;
  }
  return (
    <AppStack.Navigator screenOptions={{ headerShown: false }}>
      <AppStack.Screen name="Tabs" component={MainTabs} />
      <AppStack.Screen name="ProfileDetail" component={ProfileDetailScreen} options={{ presentation: "modal" }} />
      <AppStack.Screen name="Chat" component={ChatScreen} />
      <AppStack.Screen name="EditProfile" component={EditProfileScreen} />
      <AppStack.Screen name="Photos" component={PhotosScreen} />
      <AppStack.Screen name="Preferences" component={PreferencesScreen} />
      <AppStack.Screen name="Settings" component={SettingsScreen} />
      <AppStack.Screen name="Blocked" component={BlockedScreen} />
      <AppStack.Screen name="ChangePassword" component={ChangePasswordScreen} />
      <AppStack.Screen name="DeleteAccount" component={DeleteAccountScreen} />
    </AppStack.Navigator>
  );
}

export function RootNavigator() {
  const { status } = useAuth();
  const { colors, dark } = useTheme();
  const base = dark ? DarkTheme : DefaultTheme;
  const navTheme: Theme = {
    ...base,
    colors: {
      ...base.colors,
      primary: colors.primary,
      background: colors.background,
      card: colors.surface,
      text: colors.text,
      border: colors.border,
      notification: colors.primary
    }
  };

  return (
    <NavigationContainer theme={navTheme} documentTitle={{ formatter: () => "Lueur" }}>
      {status === "booting" ? (
        <Screen>
          <LoadingState />
        </Screen>
      ) : status === "signedOut" ? (
        <AuthStack.Navigator screenOptions={{ headerShown: false }}>
          <AuthStack.Screen name="Welcome" component={WelcomeScreen} />
          <AuthStack.Screen name="SignIn" component={SignInScreen} />
          <AuthStack.Screen name="SignUp" component={SignUpScreen} />
          <AuthStack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
        </AuthStack.Navigator>
      ) : (
        <SignedInNavigator />
      )}
    </NavigationContainer>
  );
}
