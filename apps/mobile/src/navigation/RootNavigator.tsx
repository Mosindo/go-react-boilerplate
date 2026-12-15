import React from "react";
import { DarkTheme, DefaultTheme, NavigationContainer, type Theme as NavTheme } from "@react-navigation/native";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../api/client";
import { useMyProfile, useUnreadNotifications } from "../api/queries";
import { ErrorState, LoadingState, Screen } from "../components";
import {
  ForgotPasswordScreen,
  LoginScreen,
  RegisterScreen,
  ResetPasswordScreen,
  WelcomeScreen
} from "../features/auth/AuthScreens";
import { ChatScreen } from "../features/chat/ChatScreen";
import { DiscoveryScreen } from "../features/discovery/DiscoveryScreen";
import { ProfileDetailScreen } from "../features/discovery/ProfileDetailScreen";
import { SwipeProvider } from "../features/discovery/useSwipe";
import { MatchesScreen, useMatches } from "../features/matches/MatchesScreen";
import { NotificationsScreen } from "../features/notifications/NotificationsScreen";
import { OnboardingScreen } from "../features/onboarding/OnboardingScreen";
import {
  BlockedScreen,
  EditProfileScreen,
  MeScreen,
  PhotosScreen,
  PreferencesScreen,
  SettingsScreen
} from "../features/profile/ProfileScreens";
import { RealtimeProvider } from "../realtime/RealtimeProvider";
import { useSession } from "../session/SessionProvider";
import { useTheme } from "../theme/ThemeProvider";
import type { AuthStackParamList, MainStackParamList, MainTabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const MainStack = createNativeStackNavigator<MainStackParamList>();
const Tabs = createBottomTabNavigator<MainTabParamList>();

function TabsNavigator() {
  const { colors } = useTheme();
  const unreadNotifications = useUnreadNotifications(true);
  const matches = useMatches();
  const unreadMessages = (matches.data?.pages ?? []).flatMap((p) => p.matches).reduce((sum, m) => sum + m.unreadCount, 0);
  const icons: Record<keyof MainTabParamList, [keyof typeof Ionicons.glyphMap, keyof typeof Ionicons.glyphMap]> = {
    Discover: ["flame", "flame-outline"],
    Matches: ["chatbubbles", "chatbubbles-outline"],
    Notifications: ["notifications", "notifications-outline"],
    Me: ["person-circle", "person-circle-outline"]
  };
  return (
    <SwipeProvider>
      <Tabs.Navigator
        screenOptions={({ route }) => ({
          headerShown: false,
          tabBarActiveTintColor: colors.primary,
          tabBarInactiveTintColor: colors.textSubtle,
          tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border },
          tabBarLabelStyle: { fontSize: 11, fontWeight: "600" },
          tabBarIcon: ({ focused, color, size }) => (
            <Ionicons name={icons[route.name][focused ? 0 : 1]} size={size} color={color} />
          )
        })}
      >
        <Tabs.Screen name="Discover" component={DiscoveryScreen} options={{ title: "Découvrir", tabBarTestID: "tab-discover" }} />
        <Tabs.Screen
          name="Matches"
          component={MatchesScreen}
          options={{
            title: "Matchs",
            tabBarBadge: unreadMessages > 0 ? unreadMessages : undefined,
            tabBarTestID: "tab-matches"
          }}
        />
        <Tabs.Screen
          name="Notifications"
          component={NotificationsScreen}
          options={{
            title: "Activité",
            tabBarBadge: unreadNotifications.data ? unreadNotifications.data : undefined,
            tabBarTestID: "tab-notifications"
          }}
        />
        <Tabs.Screen name="Me" component={MeScreen} options={{ title: "Profil", tabBarTestID: "tab-me" }} />
      </Tabs.Navigator>
    </SwipeProvider>
  );
}

function MainNavigator() {
  return (
    <RealtimeProvider enabled>
      <MainStack.Navigator screenOptions={{ headerShown: false }}>
        <MainStack.Screen name="Tabs" component={TabsNavigator} />
        <MainStack.Screen name="Chat" component={ChatScreen} />
        <MainStack.Screen name="ProfileDetail" component={ProfileDetailScreen} options={{ presentation: "modal" }} />
        <MainStack.Screen name="EditProfile" component={EditProfileScreen} />
        <MainStack.Screen name="Photos" component={PhotosScreen} />
        <MainStack.Screen name="Preferences" component={PreferencesScreen} />
        <MainStack.Screen name="Settings" component={SettingsScreen} />
        <MainStack.Screen name="Blocked" component={BlockedScreen} />
      </MainStack.Navigator>
    </RealtimeProvider>
  );
}

function SignedInGate() {
  const profile = useMyProfile();
  if (profile.isLoading) {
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
  if (!profile.data || !profile.data.isComplete) {
    return <OnboardingScreen profile={profile.data ?? null} />;
  }
  return <MainNavigator />;
}

function AuthNavigator() {
  return (
    <AuthStack.Navigator screenOptions={{ headerShown: false }}>
      <AuthStack.Screen name="Welcome" component={WelcomeScreen} />
      <AuthStack.Screen name="Login" component={LoginScreen} />
      <AuthStack.Screen name="Register" component={RegisterScreen} />
      <AuthStack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
      <AuthStack.Screen name="ResetPassword" component={ResetPasswordScreen} />
    </AuthStack.Navigator>
  );
}

export function RootNavigator() {
  const { status } = useSession();
  const theme = useTheme();
  const base = theme.dark ? DarkTheme : DefaultTheme;
  const navTheme: NavTheme = {
    ...base,
    colors: {
      ...base.colors,
      background: theme.colors.background,
      card: theme.colors.surface,
      border: theme.colors.border,
      primary: theme.colors.primary,
      text: theme.colors.text,
      notification: theme.colors.primary
    }
  };

  return (
    <NavigationContainer theme={navTheme}>
      {status === "booting" ? (
        <Screen>
          <LoadingState />
        </Screen>
      ) : status === "signedIn" ? (
        <SignedInGate />
      ) : (
        <AuthNavigator />
      )}
    </NavigationContainer>
  );
}
