import React, { useEffect, useMemo, useState } from "react";
import { DarkTheme, DefaultTheme, NavigationContainer, type Theme as NavTheme } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../api/client";
import { useBadges } from "../hooks/queries";
import { useAuth } from "../hooks/useAuth";
import { MatchModalProvider } from "../hooks/useMatchModal";
import { useRealtime } from "../hooks/useRealtime";
import ForgotPasswordScreen from "../screens/auth/ForgotPasswordScreen";
import LoginScreen from "../screens/auth/LoginScreen";
import RegisterScreen from "../screens/auth/RegisterScreen";
import ResetPasswordScreen from "../screens/auth/ResetPasswordScreen";
import WelcomeScreen from "../screens/auth/WelcomeScreen";
import ChatsScreen from "../screens/chats/ChatsScreen";
import ConversationScreen from "../screens/chats/ConversationScreen";
import DiscoverScreen from "../screens/discover/DiscoverScreen";
import LikesScreen from "../screens/likes/LikesScreen";
import OnboardingScreen from "../screens/onboarding/OnboardingScreen";
import BlockedUsersScreen from "../screens/profile/BlockedUsersScreen";
import ChangePasswordScreen from "../screens/profile/ChangePasswordScreen";
import DeleteAccountScreen from "../screens/profile/DeleteAccountScreen";
import EditProfileScreen from "../screens/profile/EditProfileScreen";
import MeScreen from "../screens/profile/MeScreen";
import NotificationsScreen from "../screens/profile/NotificationsScreen";
import PhotosScreen from "../screens/profile/PhotosScreen";
import PreferencesScreen from "../screens/profile/PreferencesScreen";
import PrivacyScreen from "../screens/profile/PrivacyScreen";
import ProfileDetailScreen from "../screens/shared/ProfileDetailScreen";
import { useTheme } from "../theme";
import { ErrorState, LoadingState, Screen } from "../ui";
import { navigationRef } from "./navigationRef";
import type { AuthStackParamList, MainStackParamList, MainTabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const MainStack = createNativeStackNavigator<MainStackParamList>();
const Tabs = createBottomTabNavigator<MainTabParamList>();

function AuthNavigator() {
  const theme = useTheme();
  return (
    <AuthStack.Navigator
      screenOptions={{
        headerShadowVisible: false,
        headerStyle: { backgroundColor: theme.colors.background },
        headerTintColor: theme.colors.text,
        headerTitle: "",
        headerBackTitle: "Retour",
        contentStyle: { backgroundColor: theme.colors.background }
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

const TAB_ICONS: Record<keyof MainTabParamList, [keyof typeof Ionicons.glyphMap, keyof typeof Ionicons.glyphMap]> = {
  Discover: ["compass", "compass-outline"],
  Likes: ["heart", "heart-outline"],
  Chats: ["chatbubbles", "chatbubbles-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function TabsNavigator() {
  const theme = useTheme();
  const badges = useBadges();
  const formatBadge = (count: number | undefined) => (count && count > 0 ? (count > 99 ? "99+" : count) : undefined);

  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: theme.colors.accent,
        tabBarInactiveTintColor: theme.colors.textSubtle,
        tabBarStyle: {
          backgroundColor: theme.colors.surface,
          borderTopColor: theme.colors.border,
          height: 64,
          paddingTop: 6,
          paddingBottom: 8
        },
        tabBarLabelStyle: { fontSize: 12, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: theme.colors.accent, color: theme.colors.onAccent },
        tabBarIcon: ({ focused, color, size }) => (
          <Ionicons color={color} name={TAB_ICONS[route.name][focused ? 0 : 1]} size={size} />
        )
      })}
      sceneContainerStyle={{ backgroundColor: theme.colors.background }}
    >
      <Tabs.Screen component={DiscoverScreen} name="Discover" options={{ title: "Découvrir", tabBarTestID: "tab-discover" }} />
      <Tabs.Screen
        component={LikesScreen}
        name="Likes"
        options={{ title: "Likes", tabBarTestID: "tab-likes", tabBarBadge: formatBadge(badges.data?.likesReceived) }}
      />
      <Tabs.Screen
        component={ChatsScreen}
        name="Chats"
        options={{ title: "Messages", tabBarTestID: "tab-chats", tabBarBadge: formatBadge(badges.data?.unreadMessages) }}
      />
      <Tabs.Screen
        component={MeScreen}
        name="Me"
        options={{ title: "Profil", tabBarTestID: "tab-profile", tabBarBadge: formatBadge(badges.data?.unreadNotifications) }}
      />
    </Tabs.Navigator>
  );
}

function MainNavigator({ userId }: { userId: string }) {
  const theme = useTheme();
  useRealtime(userId);
  return (
    <MainStack.Navigator screenOptions={{ headerShown: false, contentStyle: { backgroundColor: theme.colors.background } }}>
      <MainStack.Screen component={TabsNavigator} name="Tabs" />
      <MainStack.Screen component={ProfileDetailScreen} name="ProfileDetail" />
      <MainStack.Screen component={ConversationScreen} name="Conversation" />
      <MainStack.Screen component={EditProfileScreen} name="EditProfile" />
      <MainStack.Screen component={PhotosScreen} name="Photos" />
      <MainStack.Screen component={PreferencesScreen} name="Preferences" />
      <MainStack.Screen component={PrivacyScreen} name="Privacy" />
      <MainStack.Screen component={BlockedUsersScreen} name="BlockedUsers" />
      <MainStack.Screen component={NotificationsScreen} name="Notifications" />
      <MainStack.Screen component={ChangePasswordScreen} name="ChangePassword" />
      <MainStack.Screen component={DeleteAccountScreen} name="DeleteAccount" />
    </MainStack.Navigator>
  );
}

export function RootNavigator() {
  const theme = useTheme();
  const { status, me, meError, retryMe } = useAuth();
  // Onboarding stays mounted until the user finishes it, even if the profile becomes complete midway.
  const [onboarding, setOnboarding] = useState(false);

  useEffect(() => {
    if (me && !me.profileComplete) {
      setOnboarding(true);
    }
    if (!me) {
      setOnboarding(false);
    }
  }, [me]);

  const navTheme = useMemo<NavTheme>(() => {
    const base = theme.dark ? DarkTheme : DefaultTheme;
    return {
      ...base,
      colors: {
        ...base.colors,
        background: theme.colors.background,
        card: theme.colors.surface,
        border: theme.colors.border,
        primary: theme.colors.accent,
        text: theme.colors.text,
        notification: theme.colors.accent
      }
    };
  }, [theme]);

  let content: React.ReactNode;
  if (status === "booting") {
    content = (
      <Screen>
        <LoadingState label="Un instant…" />
      </Screen>
    );
  } else if (status === "signedOut") {
    content = <AuthNavigator />;
  } else if (!me) {
    content = (
      <Screen>
        <ErrorState message={errorMessage(meError, "Impossible de charger votre compte.")} onRetry={retryMe} />
      </Screen>
    );
  } else if (onboarding || !me.profileComplete) {
    content = <OnboardingScreen onFinished={() => setOnboarding(false)} />;
  } else {
    content = (
      <MatchModalProvider>
        <MainNavigator userId={me.id} />
      </MatchModalProvider>
    );
  }

  return (
    <NavigationContainer ref={navigationRef} theme={navTheme}>
      {content}
    </NavigationContainer>
  );
}
