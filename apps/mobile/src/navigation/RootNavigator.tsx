import React, { useEffect, useState } from "react";
import { DarkTheme, NavigationContainer, type Theme } from "@react-navigation/native";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import { MatchModal } from "../components/MatchModal";
import { useConversations, useMyProfile, useNotifications } from "../hooks/queries";
import { useAuth } from "../hooks/useAuth";
import { RealtimeProvider, useRealtime } from "../realtime/RealtimeProvider";
import ForgotPasswordScreen from "../screens/auth/ForgotPasswordScreen";
import LoginScreen from "../screens/auth/LoginScreen";
import RegisterScreen from "../screens/auth/RegisterScreen";
import WelcomeScreen from "../screens/auth/WelcomeScreen";
import ChatsScreen from "../screens/chats/ChatsScreen";
import ChatThreadScreen from "../screens/chats/ChatThreadScreen";
import DiscoverScreen from "../screens/discover/DiscoverScreen";
import AccountScreen from "../screens/me/AccountScreen";
import EditProfileScreen from "../screens/me/EditProfileScreen";
import MeScreen from "../screens/me/MeScreen";
import PhotosScreen from "../screens/me/PhotosScreen";
import PreferencesScreen from "../screens/me/PreferencesScreen";
import PrivacyScreen from "../screens/me/PrivacyScreen";
import NotificationsScreen from "../screens/notifications/NotificationsScreen";
import OnboardingScreen from "../screens/onboarding/OnboardingScreen";
import ProfileDetailScreen from "../screens/profile/ProfileDetailScreen";
import { ErrorState, LoadingState, colors } from "../shared/ui";
import type { AppStackParamList, AuthStackParamList, MainTabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const AppStack = createNativeStackNavigator<AppStackParamList>();
const Tabs = createBottomTabNavigator<MainTabParamList>();

const theme: Theme = {
  ...DarkTheme,
  colors: {
    ...DarkTheme.colors,
    primary: colors.primary,
    background: colors.background,
    card: colors.backgroundElevated,
    text: colors.text,
    border: colors.border,
    notification: colors.primary
  }
};

const stackScreenOptions = {
  headerStyle: { backgroundColor: colors.background },
  headerTintColor: colors.text,
  headerShadowVisible: false,
  headerBackTitle: "Retour",
  contentStyle: { backgroundColor: colors.background }
};

type IconName = React.ComponentProps<typeof Ionicons>["name"];
const tabIcons: Record<keyof MainTabParamList, [IconName, IconName]> = {
  Discover: ["flame", "flame-outline"],
  Chats: ["chatbubbles", "chatbubbles-outline"],
  Notifications: ["notifications", "notifications-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function MainTabs() {
  const { connected } = useRealtime();
  const chats = useConversations(!connected);
  const notifications = useNotifications();
  const unreadChats = chats.data?.totalUnread ?? 0;
  const newMatches = chats.data?.chats.filter((c) => !c.lastMessage).length ?? 0;
  const unreadNotifications = notifications.data?.pages[0]?.unreadCount ?? 0;
  const badge = (n: number) => (n > 0 ? (n > 9 ? "9+" : n) : undefined);

  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: {
          backgroundColor: colors.backgroundElevated,
          borderTopColor: colors.border,
          height: 64,
          paddingBottom: 8,
          paddingTop: 6
        },
        tabBarLabelStyle: { fontSize: 11, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.onPrimary, fontSize: 10 },
        tabBarIcon: ({ focused, color, size }) => (
          <Ionicons color={color} name={tabIcons[route.name][focused ? 0 : 1]} size={size} />
        )
      })}
    >
      <Tabs.Screen component={DiscoverScreen} name="Discover" options={{ title: "Découvrir", tabBarTestID: "tab-discover" }} />
      <Tabs.Screen
        component={ChatsScreen}
        name="Chats"
        options={{ title: "Messages", tabBarBadge: badge(unreadChats + newMatches), tabBarTestID: "tab-chats" }}
      />
      <Tabs.Screen
        component={NotificationsScreen}
        name="Notifications"
        options={{ title: "Activité", tabBarBadge: badge(unreadNotifications), tabBarTestID: "tab-notifications" }}
      />
      <Tabs.Screen component={MeScreen} name="Me" options={{ title: "Profil", tabBarTestID: "tab-me" }} />
    </Tabs.Navigator>
  );
}

function MainApp() {
  return (
    <>
      <AppStack.Navigator screenOptions={stackScreenOptions}>
        <AppStack.Screen component={MainTabs} name="Tabs" options={{ headerShown: false }} />
        <AppStack.Screen component={ProfileDetailScreen} name="ProfileDetail" options={{ title: "", headerTransparent: true }} />
        <AppStack.Screen component={ChatThreadScreen} name="ChatThread" options={{ title: "" }} />
        <AppStack.Screen component={EditProfileScreen} name="EditProfile" options={{ title: "Modifier mon profil" }} />
        <AppStack.Screen component={PhotosScreen} name="Photos" options={{ title: "Mes photos" }} />
        <AppStack.Screen component={PreferencesScreen} name="Preferences" options={{ title: "Préférences" }} />
        <AppStack.Screen component={PrivacyScreen} name="Privacy" options={{ title: "Confidentialité" }} />
        <AppStack.Screen component={AccountScreen} name="Account" options={{ title: "Compte" }} />
      </AppStack.Navigator>
      <MatchModal />
    </>
  );
}

function AuthenticatedRoot() {
  const { data: profile, isLoading, isError, refetch } = useMyProfile();
  const [onboarding, setOnboarding] = useState(false);
  const incomplete = !isLoading && !isError && !profile?.isComplete;

  // Stay in onboarding until the member finishes the last step, even if the
  // profile becomes "complete" (first photo) midway.
  useEffect(() => {
    if (incomplete) setOnboarding(true);
  }, [incomplete]);

  if (isLoading) return <LoadingState label="Chargement de votre profil…" />;
  if (isError) return <ErrorState message="Impossible de charger votre profil." onRetry={() => void refetch()} />;
  if (incomplete || onboarding) {
    return <OnboardingScreen onFinish={() => setOnboarding(false)} profile={profile ?? null} />;
  }
  return (
    <RealtimeProvider enabled>
      <MainApp />
    </RealtimeProvider>
  );
}

export function RootNavigator() {
  const { isBooting, isAuthenticated } = useAuth();
  if (isBooting) {
    return <LoadingState label="Ouverture de Lueur…" />;
  }
  return (
    <NavigationContainer documentTitle={{ formatter: () => "Lueur" }} theme={theme}>
      {isAuthenticated ? (
        <AuthenticatedRoot />
      ) : (
        <AuthStack.Navigator screenOptions={stackScreenOptions}>
          <AuthStack.Screen component={WelcomeScreen} name="Welcome" options={{ headerShown: false }} />
          <AuthStack.Screen component={LoginScreen} name="Login" options={{ title: "Connexion" }} />
          <AuthStack.Screen component={RegisterScreen} name="Register" options={{ title: "Inscription" }} />
          <AuthStack.Screen component={ForgotPasswordScreen} name="ForgotPassword" options={{ title: "Mot de passe oublié" }} />
        </AuthStack.Navigator>
      )}
    </NavigationContainer>
  );
}
