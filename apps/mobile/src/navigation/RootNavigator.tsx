import { Ionicons } from "@expo/vector-icons";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { DarkTheme, DefaultTheme, NavigationContainer, createNavigationContainerRef } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import React, { useEffect, useMemo, useState } from "react";
import { errorMessage } from "../lib/errors";
import { useAuth } from "../state/AuthProvider";
import { useConversations, useMyProfile, useUnreadNotifications } from "../state/queries";
import { RealtimeProvider, useRealtime } from "../state/RealtimeProvider";
import { useTheme } from "../theme/ThemeProvider";
import { ErrorState, Loading, Screen } from "../ui";
import { ForgotPasswordScreen } from "../screens/auth/ForgotPasswordScreen";
import { LoginScreen } from "../screens/auth/LoginScreen";
import { RegisterScreen } from "../screens/auth/RegisterScreen";
import { WelcomeScreen } from "../screens/auth/WelcomeScreen";
import { ChatScreen } from "../screens/chat/ChatScreen";
import { ConversationsScreen } from "../screens/chat/ConversationsScreen";
import { DiscoverScreen } from "../screens/discover/DiscoverScreen";
import { MatchScreen } from "../screens/discover/MatchScreen";
import { ActivityScreen } from "../screens/notifications/ActivityScreen";
import { OnboardingScreen } from "../screens/onboarding/OnboardingScreen";
import { ChangePasswordScreen, DeleteAccountScreen } from "../screens/profile/AccountScreens";
import { BlockedScreen } from "../screens/profile/BlockedScreen";
import { EditPhotosScreen } from "../screens/profile/EditPhotosScreen";
import { EditProfileScreen } from "../screens/profile/EditProfileScreen";
import { MeScreen } from "../screens/profile/MeScreen";
import { PreferencesScreen } from "../screens/profile/PreferencesScreen";
import { ProfileDetailScreen } from "../screens/profile/ProfileDetailScreen";
import { ReportScreen } from "../screens/profile/ReportScreen";
import { SettingsScreen } from "../screens/profile/SettingsScreen";
import type { RootStackParamList, TabParamList } from "./types";

const Stack = createNativeStackNavigator<RootStackParamList>();
const Tab = createBottomTabNavigator<TabParamList>();
export const navigationRef = createNavigationContainerRef<RootStackParamList>();

function Tabs() {
  const { colors } = useTheme();
  const { status } = useRealtime();
  const conversations = useConversations(status === "online");
  const unreadNotifications = useUnreadNotifications(status === "online");
  const unreadMessages = (conversations.data ?? []).reduce((sum, c) => sum + c.unreadCount, 0);
  const badge = (n: number | undefined) => (n && n > 0 ? (n > 99 ? "99+" : n) : undefined);

  return (
    <Tab.Navigator
      screenOptions={{
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border },
        tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.onPrimary },
        tabBarLabelStyle: { fontSize: 11.5, fontWeight: "600" }
      }}
    >
      <Tab.Screen
        name="Discover"
        component={DiscoverScreen}
        options={{
          title: "Découvrir",
          tabBarIcon: ({ color, focused }) => <Ionicons name={focused ? "flame" : "flame-outline"} size={24} color={color} />
        }}
      />
      <Tab.Screen
        name="Messages"
        component={ConversationsScreen}
        options={{
          title: "Messages",
          tabBarBadge: badge(unreadMessages),
          tabBarIcon: ({ color, focused }) => <Ionicons name={focused ? "chatbubbles" : "chatbubbles-outline"} size={24} color={color} />
        }}
      />
      <Tab.Screen
        name="Activity"
        component={ActivityScreen}
        options={{
          title: "Activité",
          tabBarBadge: badge(unreadNotifications.data),
          tabBarIcon: ({ color, focused }) => (
            <Ionicons name={focused ? "notifications" : "notifications-outline"} size={24} color={color} />
          )
        }}
      />
      <Tab.Screen
        name="Me"
        component={MeScreen}
        options={{
          title: "Profil",
          tabBarIcon: ({ color, focused }) => <Ionicons name={focused ? "person" : "person-outline"} size={24} color={color} />
        }}
      />
    </Tab.Navigator>
  );
}

function SignedIn() {
  const profile = useMyProfile();
  const { setOpenConversation } = useRealtime();
  // Decided once per session so uploading the first photo mid-onboarding
  // does not yank the member out of the flow.
  const [onboarding, setOnboarding] = useState<boolean | null>(null);

  useEffect(() => {
    if (onboarding === null && profile.isSuccess) {
      setOnboarding(!profile.data || !profile.data.isComplete);
    }
  }, [onboarding, profile.isSuccess, profile.data]);

  useEffect(() => {
    setOpenConversation((conversationId, peerName) => {
      if (navigationRef.isReady()) navigationRef.navigate("Chat", { conversationId, peerName });
    });
  }, [setOpenConversation]);

  if (profile.isError && onboarding === null) {
    return (
      <Screen>
        <ErrorState message={errorMessage(profile.error)} onRetry={() => void profile.refetch()} />
      </Screen>
    );
  }
  if (onboarding === null) {
    return (
      <Screen>
        <Loading />
      </Screen>
    );
  }

  return (
    <Stack.Navigator screenOptions={{ headerShown: false }}>
      {onboarding ? (
        <Stack.Screen name="Onboarding">
          {() => <OnboardingScreen initial={profile.data ?? null} onDone={() => setOnboarding(false)} />}
        </Stack.Screen>
      ) : (
        <>
          <Stack.Screen name="Tabs" component={Tabs} />
          <Stack.Screen name="Chat" component={ChatScreen} />
          <Stack.Screen name="ProfileDetail" component={ProfileDetailScreen} />
          <Stack.Screen name="EditProfile" component={EditProfileScreen} />
          <Stack.Screen name="EditPhotos" component={EditPhotosScreen} />
          <Stack.Screen name="Preferences" component={PreferencesScreen} />
          <Stack.Screen name="Settings" component={SettingsScreen} />
          <Stack.Screen name="Blocked" component={BlockedScreen} />
          <Stack.Screen name="ChangePassword" component={ChangePasswordScreen} />
          <Stack.Screen name="DeleteAccount" component={DeleteAccountScreen} />
          <Stack.Screen name="Report" component={ReportScreen} options={{ presentation: "modal" }} />
          <Stack.Screen name="Match" component={MatchScreen} options={{ presentation: "transparentModal", animation: "fade" }} />
        </>
      )}
    </Stack.Navigator>
  );
}

export function RootNavigator() {
  const { status, user } = useAuth();
  const theme = useTheme();
  const navTheme = useMemo(() => {
    const base = theme.scheme === "dark" ? DarkTheme : DefaultTheme;
    return {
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
  }, [theme]);

  if (status === "booting") {
    return (
      <Screen>
        <Loading />
      </Screen>
    );
  }

  return (
    <NavigationContainer ref={navigationRef} theme={navTheme}>
      {status === "signedIn" && user ? (
        <RealtimeProvider userId={user.id}>
          <SignedIn />
        </RealtimeProvider>
      ) : status === "signedIn" ? (
        // Restored session while offline: user details arrive once online.
        <Screen>
          <Loading label="Connexion…" />
        </Screen>
      ) : (
        <Stack.Navigator screenOptions={{ headerShown: false }}>
          <Stack.Screen name="Welcome" component={WelcomeScreen} />
          <Stack.Screen name="Login" component={LoginScreen} />
          <Stack.Screen name="Register" component={RegisterScreen} />
          <Stack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
        </Stack.Navigator>
      )}
    </NavigationContainer>
  );
}
