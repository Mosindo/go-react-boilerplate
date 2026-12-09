import React, { useEffect, useState } from "react";
import { DarkTheme, DefaultTheme, NavigationContainer, type Theme as NavTheme } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { Ionicons } from "@expo/vector-icons";
import ForgotPasswordScreen from "../screens/auth/ForgotPasswordScreen";
import LoginScreen from "../screens/auth/LoginScreen";
import RegisterScreen from "../screens/auth/RegisterScreen";
import ResetPasswordScreen from "../screens/auth/ResetPasswordScreen";
import WelcomeScreen from "../screens/auth/WelcomeScreen";
import ChatScreen from "../screens/chat/ChatScreen";
import DiscoverScreen from "../screens/discover/DiscoverScreen";
import MatchesScreen from "../screens/matches/MatchesScreen";
import NotificationsScreen from "../screens/notifications/NotificationsScreen";
import OnboardingScreen from "../screens/onboarding/OnboardingScreen";
import EditProfileScreen from "../screens/profile/EditProfileScreen";
import MeScreen from "../screens/profile/MeScreen";
import PhotosScreen from "../screens/profile/PhotosScreen";
import ProfileDetailScreen from "../screens/profile/ProfileDetailScreen";
import BlockedScreen from "../screens/settings/BlockedScreen";
import DeleteAccountScreen from "../screens/settings/DeleteAccountScreen";
import PreferencesScreen from "../screens/settings/PreferencesScreen";
import ReportScreen from "../screens/settings/ReportScreen";
import SettingsScreen from "../screens/settings/SettingsScreen";
import { useAuth } from "../state/AuthProvider";
import { useOwnProfile, useUnreadMessages, useUnreadNotifications } from "../state/hooks";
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
  const unreadMessages = useUnreadMessages();
  const unreadNotifications = useUnreadNotifications();
  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border },
        tabBarLabelStyle: { fontSize: 12, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.onPrimary },
        tabBarIcon: ({ focused, color, size }) => (
          <Ionicons color={color} name={TAB_ICONS[route.name][focused ? 0 : 1]} size={size} />
        )
      })}
    >
      <Tabs.Screen component={DiscoverScreen} name="Discover" options={{ title: "Découvrir", tabBarTestID: "tab-discover" }} />
      <Tabs.Screen
        component={MatchesScreen}
        name="Matches"
        options={{ title: "Matchs", tabBarBadge: unreadMessages || undefined, tabBarTestID: "tab-matches" }}
      />
      <Tabs.Screen
        component={NotificationsScreen}
        name="Activity"
        options={{ title: "Activité", tabBarBadge: unreadNotifications || undefined, tabBarTestID: "tab-activity" }}
      />
      <Tabs.Screen component={MeScreen} name="Me" options={{ title: "Moi", tabBarTestID: "tab-me" }} />
    </Tabs.Navigator>
  );
}

function SignedInNavigator() {
  const { colors } = useTheme();
  const own = useOwnProfile();
  // Onboarding stays mounted until the member finishes it, even though the
  // profile becomes "complete" as soon as a first photo is uploaded.
  const [onboarding, setOnboarding] = useState<boolean | null>(null);

  useEffect(() => {
    if (own.data && onboarding === null) {
      setOnboarding(!own.data.completion.isComplete);
    }
  }, [own.data, onboarding]);

  if (own.isLoading || (own.data && onboarding === null)) {
    return (
      <Screen>
        <LoadingState label="Préparation de votre espace…" />
      </Screen>
    );
  }
  if (own.isError || !own.data) {
    return (
      <Screen>
        <ErrorState onRetry={() => own.refetch()} />
      </Screen>
    );
  }
  if (onboarding || !own.data.completion.isComplete) {
    return <OnboardingScreen data={own.data} onFinish={() => setOnboarding(false)} />;
  }

  return (
    <AppStack.Navigator
      screenOptions={{
        headerTintColor: colors.text,
        headerStyle: { backgroundColor: colors.background },
        headerShadowVisible: false,
        contentStyle: { backgroundColor: colors.background },
        headerBackTitle: "Retour"
      }}
    >
      <AppStack.Screen component={MainTabs} name="Tabs" options={{ headerShown: false }} />
      <AppStack.Screen component={ChatScreen} name="Chat" options={{ headerShown: false }} />
      <AppStack.Screen
        component={ProfileDetailScreen}
        name="ProfileDetail"
        options={{ headerShown: false, presentation: "modal" }}
      />
      <AppStack.Screen component={EditProfileScreen} name="EditProfile" options={{ title: "Modifier mon profil" }} />
      <AppStack.Screen component={PhotosScreen} name="Photos" options={{ title: "Mes photos" }} />
      <AppStack.Screen component={PreferencesScreen} name="Preferences" options={{ title: "Préférences" }} />
      <AppStack.Screen component={SettingsScreen} name="Settings" options={{ title: "Confidentialité et compte" }} />
      <AppStack.Screen component={BlockedScreen} name="Blocked" options={{ title: "Membres bloqués" }} />
      <AppStack.Screen component={ReportScreen} name="Report" options={{ title: "Signaler", presentation: "modal" }} />
      <AppStack.Screen component={DeleteAccountScreen} name="DeleteAccount" options={{ title: "Supprimer mon compte" }} />
    </AppStack.Navigator>
  );
}

function SignedOutNavigator() {
  const { colors } = useTheme();
  return (
    <AuthStack.Navigator
      screenOptions={{
        headerTintColor: colors.text,
        headerStyle: { backgroundColor: colors.background },
        headerShadowVisible: false,
        headerTitle: "",
        headerBackTitle: "Retour",
        contentStyle: { backgroundColor: colors.background }
      }}
    >
      <AuthStack.Screen component={WelcomeScreen} name="Welcome" options={{ headerShown: false }} />
      <AuthStack.Screen component={LoginScreen} name="Login" />
      <AuthStack.Screen component={RegisterScreen} name="Register" />
      <AuthStack.Screen component={ForgotPasswordScreen} name="ForgotPassword" />
      <AuthStack.Screen component={ResetPasswordScreen} name="ResetPassword" />
    </AuthStack.Navigator>
  );
}

export function RootNavigator() {
  const { status, user } = useAuth();
  const { colors, scheme } = useTheme();
  const base = scheme === "dark" ? DarkTheme : DefaultTheme;
  const navTheme: NavTheme = {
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

  if (status === "booting") {
    return (
      <Screen>
        <LoadingState label="Ouverture de Lueur…" />
      </Screen>
    );
  }
  return (
    <NavigationContainer documentTitle={{ formatter: () => "Lueur" }} theme={navTheme}>
      {status === "signedIn" ? <SignedInNavigator key={user?.id ?? "me"} /> : <SignedOutNavigator />}
    </NavigationContainer>
  );
}
