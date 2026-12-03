import React, { useEffect, useState } from "react";
import { DarkTheme, DefaultTheme, NavigationContainer, type Theme as NavTheme } from "@react-navigation/native";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { Ionicons } from "@expo/vector-icons";
import { useQuery } from "@tanstack/react-query";
import { errorMessage } from "../api/client";
import { matchesApi } from "../api/endpoints";
import { queryKeys } from "../api/queryKeys";
import { useAuth, useMe } from "../auth/AuthProvider";
import ForgotPasswordScreen from "../features/auth/ForgotPasswordScreen";
import LoginScreen from "../features/auth/LoginScreen";
import RegisterScreen from "../features/auth/RegisterScreen";
import WelcomeScreen from "../features/auth/WelcomeScreen";
import DiscoverScreen from "../features/discover/DiscoverScreen";
import ProfileDetailScreen from "../features/discover/ProfileDetailScreen";
import LikesScreen from "../features/likes/LikesScreen";
import ChatScreen from "../features/matches/ChatScreen";
import MatchesScreen from "../features/matches/MatchesScreen";
import NotificationsScreen from "../features/notifications/NotificationsScreen";
import OnboardingScreen from "../features/onboarding/OnboardingScreen";
import BlockedScreen from "../features/profile/BlockedScreen";
import DeleteAccountScreen from "../features/profile/DeleteAccountScreen";
import EditProfileScreen from "../features/profile/EditProfileScreen";
import MyProfileScreen from "../features/profile/MyProfileScreen";
import PhotosScreen from "../features/profile/PhotosScreen";
import PreferencesScreen from "../features/profile/PreferencesScreen";
import PrivacyScreen from "../features/profile/PrivacyScreen";
import ReportScreen from "../features/safety/ReportScreen";
import { RealtimeProvider, useRealtimeConnected } from "../realtime/RealtimeProvider";
import { useTheme } from "../theme/ThemeProvider";
import { Button, ErrorState, LoadingState, Screen } from "../ui";
import type { AuthStackParamList, MainStackParamList, TabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const MainStack = createNativeStackNavigator<MainStackParamList>();
const Tabs = createBottomTabNavigator<TabParamList>();

function TabsNavigator() {
  const t = useTheme();
  const connected = useRealtimeConnected();
  const unread = useQuery({
    queryKey: queryKeys.unreadMessages,
    queryFn: matchesApi.unreadCount,
    refetchInterval: connected ? false : 20_000
  });
  const icon = (name: keyof typeof Ionicons.glyphMap, active: keyof typeof Ionicons.glyphMap) =>
    function TabIcon({ focused, color, size }: { focused: boolean; color: string; size: number }) {
      return <Ionicons color={color} name={focused ? active : name} size={size} />;
    };
  return (
    <Tabs.Navigator
      screenOptions={{
        headerShown: false,
        tabBarActiveTintColor: t.colors.primary,
        tabBarInactiveTintColor: t.colors.textSubtle,
        tabBarStyle: { backgroundColor: t.colors.surface, borderTopColor: t.colors.border },
        tabBarLabelStyle: { fontSize: 11, fontWeight: "600" }
      }}
    >
      <Tabs.Screen
        component={DiscoverScreen}
        name="Discover"
        options={{ title: "Découvrir", tabBarIcon: icon("flame-outline", "flame"), tabBarButtonTestID: "tab-discover" }}
      />
      <Tabs.Screen
        component={LikesScreen}
        name="Likes"
        options={{ title: "Likes", tabBarIcon: icon("heart-outline", "heart"), tabBarButtonTestID: "tab-likes" }}
      />
      <Tabs.Screen
        component={MatchesScreen}
        name="Matches"
        options={{
          title: "Messages",
          tabBarIcon: icon("chatbubbles-outline", "chatbubbles"),
          tabBarBadge: unread.data ? unread.data : undefined,
          tabBarBadgeStyle: { backgroundColor: t.colors.primary, color: t.colors.onPrimary },
          tabBarButtonTestID: "tab-matches"
        }}
      />
      <Tabs.Screen
        component={MyProfileScreen}
        name="Me"
        options={{
          title: "Profil",
          tabBarIcon: icon("person-circle-outline", "person-circle"),
          tabBarButtonTestID: "tab-me"
        }}
      />
    </Tabs.Navigator>
  );
}

function MainNavigator() {
  return (
    <MainStack.Navigator screenOptions={{ headerShown: false }}>
      <MainStack.Screen component={TabsNavigator} name="Tabs" />
      <MainStack.Screen component={ChatScreen} name="Chat" />
      <MainStack.Screen component={ProfileDetailScreen} name="ProfileDetail" />
      <MainStack.Screen component={EditProfileScreen} name="EditProfile" />
      <MainStack.Screen component={PhotosScreen} name="Photos" />
      <MainStack.Screen component={PreferencesScreen} name="Preferences" />
      <MainStack.Screen component={PrivacyScreen} name="Privacy" />
      <MainStack.Screen component={BlockedScreen} name="Blocked" />
      <MainStack.Screen component={DeleteAccountScreen} name="DeleteAccount" />
      <MainStack.Screen component={NotificationsScreen} name="Notifications" />
      <MainStack.Screen component={ReportScreen} name="Report" options={{ presentation: "modal" }} />
    </MainStack.Navigator>
  );
}

function SignedIn() {
  const me = useMe();
  const { signOut } = useAuth();
  const [onboarding, setOnboarding] = useState(false);
  const incomplete = me.data ? !me.data.isComplete : false;

  useEffect(() => {
    if (incomplete) {
      setOnboarding(true);
    }
  }, [incomplete]);

  if (me.isPending) {
    return <LoadingState label="Chargement de votre profil…" />;
  }
  if (me.isError) {
    return (
      <Screen>
        <ErrorState message={errorMessage(me.error)} onRetry={() => me.refetch()} />
        <Button label="Se déconnecter" onPress={() => void signOut()} variant="ghost" />
      </Screen>
    );
  }
  if (onboarding || incomplete) {
    return <OnboardingScreen me={me.data} onFinish={() => setOnboarding(false)} />;
  }
  return (
    <RealtimeProvider myId={me.data.user.id}>
      <MainNavigator />
    </RealtimeProvider>
  );
}

function SignedOut() {
  return (
    <AuthStack.Navigator screenOptions={{ headerShown: false }}>
      <AuthStack.Screen component={WelcomeScreen} name="Welcome" />
      <AuthStack.Screen component={LoginScreen} name="Login" />
      <AuthStack.Screen component={RegisterScreen} name="Register" />
      <AuthStack.Screen component={ForgotPasswordScreen} name="ForgotPassword" />
    </AuthStack.Navigator>
  );
}

export function RootNavigator() {
  const t = useTheme();
  const { status } = useAuth();
  const base = t.dark ? DarkTheme : DefaultTheme;
  const navTheme: NavTheme = {
    ...base,
    colors: {
      ...base.colors,
      background: t.colors.background,
      card: t.colors.surface,
      border: t.colors.border,
      primary: t.colors.primary,
      text: t.colors.text,
      notification: t.colors.primary
    }
  };
  return (
    <NavigationContainer theme={navTheme}>
      {status === "booting" ? <LoadingState /> : status === "signedIn" ? <SignedIn /> : <SignedOut />}
    </NavigationContainer>
  );
}
