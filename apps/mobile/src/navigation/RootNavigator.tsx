import React, { useMemo } from "react";
import { DarkTheme, DefaultTheme, NavigationContainer, type Theme as NavTheme } from "@react-navigation/native";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import { useAuth } from "../auth/AuthProvider";
import { useBadges } from "../features/chat/hooks";
import { MatchCenter } from "../features/discover/MatchCenter";
import ChatScreen from "../screens/chat/ChatScreen";
import ConversationsScreen from "../screens/chat/ConversationsScreen";
import DiscoverScreen from "../screens/discover/DiscoverScreen";
import ProfileDetailScreen from "../screens/discover/ProfileDetailScreen";
import ForgotPasswordScreen from "../screens/auth/ForgotPasswordScreen";
import LoginScreen from "../screens/auth/LoginScreen";
import RegisterScreen from "../screens/auth/RegisterScreen";
import WelcomeScreen from "../screens/auth/WelcomeScreen";
import BlockedUsersScreen from "../screens/me/BlockedUsersScreen";
import EditPhotosScreen from "../screens/me/EditPhotosScreen";
import EditProfileScreen from "../screens/me/EditProfileScreen";
import MeScreen from "../screens/me/MeScreen";
import PreferencesScreen from "../screens/me/PreferencesScreen";
import ReportScreen from "../screens/me/ReportScreen";
import SettingsScreen from "../screens/me/SettingsScreen";
import NotificationsScreen from "../screens/notifications/NotificationsScreen";
import OnboardingScreen from "../screens/onboarding/OnboardingScreen";
import { useTheme } from "../theme";
import { LoadingState, Screen } from "../ui";
import { navigationRef } from "./navigationRef";
import type { AppStackParamList, AuthStackParamList, TabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const AppStack = createNativeStackNavigator<AppStackParamList>();
const Tabs = createBottomTabNavigator<TabParamList>();

const tabIcons: Record<keyof TabParamList, [keyof typeof Ionicons.glyphMap, keyof typeof Ionicons.glyphMap]> = {
  Discover: ["flame", "flame-outline"],
  Matches: ["chatbubbles", "chatbubbles-outline"],
  Notifications: ["notifications", "notifications-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function TabsNavigator() {
  const { colors } = useTheme();
  const badges = useBadges();
  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border },
        tabBarIcon: ({ focused, color, size }) => (
          <Ionicons name={tabIcons[route.name][focused ? 0 : 1]} size={size} color={color} />
        ),
        tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.primaryText }
      })}
    >
      <Tabs.Screen name="Discover" component={DiscoverScreen} options={{ title: "Découvrir" }} />
      <Tabs.Screen
        name="Matches"
        component={ConversationsScreen}
        options={{ title: "Matchs", tabBarBadge: badges.data?.unreadConversations || undefined }}
      />
      <Tabs.Screen
        name="Notifications"
        component={NotificationsScreen}
        options={{ title: "Activité", tabBarBadge: badges.data?.unreadNotifications || undefined }}
      />
      <Tabs.Screen name="Me" component={MeScreen} options={{ title: "Profil" }} />
    </Tabs.Navigator>
  );
}

function AppNavigator() {
  const { colors } = useTheme();
  return (
    <MatchCenter>
      <AppStack.Navigator
        screenOptions={{
          headerStyle: { backgroundColor: colors.background },
          headerTintColor: colors.text,
          headerShadowVisible: false,
          headerBackTitle: "Retour",
          contentStyle: { backgroundColor: colors.background }
        }}
      >
        <AppStack.Screen name="Tabs" component={TabsNavigator} options={{ headerShown: false }} />
        <AppStack.Screen
          name="ProfileDetail"
          component={ProfileDetailScreen}
          options={{ headerShown: false, presentation: "fullScreenModal" }}
        />
        <AppStack.Screen name="Chat" component={ChatScreen} options={{ headerShown: false }} />
        <AppStack.Screen name="EditProfile" component={EditProfileScreen} options={{ title: "Mon profil" }} />
        <AppStack.Screen name="EditPhotos" component={EditPhotosScreen} options={{ title: "Mes photos" }} />
        <AppStack.Screen
          name="Preferences"
          component={PreferencesScreen}
          options={{ title: "Critères de recherche" }}
        />
        <AppStack.Screen name="Settings" component={SettingsScreen} options={{ title: "Confidentialité et compte" }} />
        <AppStack.Screen name="BlockedUsers" component={BlockedUsersScreen} options={{ title: "Membres bloqués" }} />
        <AppStack.Screen
          name="Report"
          component={ReportScreen}
          options={{ title: "Signaler", presentation: "modal" }}
        />
      </AppStack.Navigator>
    </MatchCenter>
  );
}

function AuthNavigator() {
  const { colors } = useTheme();
  return (
    <AuthStack.Navigator
      screenOptions={{
        headerStyle: { backgroundColor: colors.background },
        headerTintColor: colors.text,
        headerShadowVisible: false,
        headerTitle: "",
        headerBackTitle: "Retour",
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

export function RootNavigator() {
  const { status, user } = useAuth();
  const theme = useTheme();

  const navTheme = useMemo<NavTheme>(() => {
    const base = theme.dark ? DarkTheme : DefaultTheme;
    return {
      ...base,
      colors: {
        ...base.colors,
        primary: theme.colors.primary,
        background: theme.colors.background,
        card: theme.colors.surface,
        text: theme.colors.text,
        border: theme.colors.border,
        notification: theme.colors.primary
      }
    };
  }, [theme]);

  if (status === "booting") {
    return (
      <Screen>
        <LoadingState />
      </Screen>
    );
  }

  return (
    <NavigationContainer ref={navigationRef} theme={navTheme} documentTitle={{ formatter: () => "Lueur" }}>
      {status === "signedOut" || !user ? (
        <AuthNavigator />
      ) : !user.profileComplete ? (
        <OnboardingScreen />
      ) : (
        <AppNavigator />
      )}
    </NavigationContainer>
  );
}
