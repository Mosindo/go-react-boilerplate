import { Ionicons } from "@expo/vector-icons";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { DarkTheme, DefaultTheme, NavigationContainer } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import React, { useMemo } from "react";
import { errorMessage } from "../api/client";
import { ForgotPasswordScreen } from "../features/auth/ForgotPasswordScreen";
import { LoginScreen } from "../features/auth/LoginScreen";
import { RegisterScreen } from "../features/auth/RegisterScreen";
import { WelcomeScreen } from "../features/auth/WelcomeScreen";
import { ConversationScreen } from "../features/chat/ConversationScreen";
import { MatchesScreen } from "../features/chat/MatchesScreen";
import { DiscoverScreen } from "../features/discover/DiscoverScreen";
import { NotificationsScreen } from "../features/notifications/NotificationsScreen";
import { OnboardingScreen } from "../features/onboarding/OnboardingScreen";
import { EditProfileScreen } from "../features/profile/EditProfileScreen";
import { MyProfileScreen } from "../features/profile/MyProfileScreen";
import { PhotosScreen } from "../features/profile/PhotosScreen";
import { PreferencesScreen } from "../features/profile/PreferencesScreen";
import { ProfileDetailScreen } from "../features/profile/ProfileDetailScreen";
import { BlockedUsersScreen } from "../features/settings/BlockedUsersScreen";
import { ChangePasswordScreen } from "../features/settings/ChangePasswordScreen";
import { DeleteAccountScreen } from "../features/settings/DeleteAccountScreen";
import { SettingsScreen } from "../features/settings/SettingsScreen";
import { useAuth } from "../hooks/useAuth";
import { useConversations, useMe, useNotifications } from "../hooks/queries";
import { RealtimeProvider, useRealtime } from "../hooks/useRealtime";
import { useTheme } from "../theme/ThemeProvider";
import { Button, ErrorState, LoadingState, Screen, Text } from "../ui";
import type { AppStackParamList, AuthStackParamList, TabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const AppStack = createNativeStackNavigator<AppStackParamList>();
const Tab = createBottomTabNavigator<TabParamList>();

function Tabs() {
  const { colors } = useTheme();
  const { connected } = useRealtime();
  const conversations = useConversations(!connected);
  const notifications = useNotifications(!connected);
  const unreadChats = conversations.data?.pages[0]?.unreadConversations ?? 0;
  const unreadNotifications = notifications.data?.pages[0]?.unreadCount ?? 0;
  const icons: Record<keyof TabParamList, [keyof typeof Ionicons.glyphMap, keyof typeof Ionicons.glyphMap]> = {
    Discover: ["flame", "flame-outline"],
    Matches: ["chatbubbles", "chatbubbles-outline"],
    Notifications: ["notifications", "notifications-outline"],
    MyProfile: ["person-circle", "person-circle-outline"]
  };
  return (
    <Tab.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border, height: 64, paddingTop: 6, paddingBottom: 8 },
        tabBarLabelStyle: { fontSize: 11, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.onPrimary, fontSize: 11 },
        tabBarIcon: ({ focused, color, size }) => <Ionicons name={icons[route.name][focused ? 0 : 1]} size={size} color={color} />
      })}
    >
      <Tab.Screen name="Discover" component={DiscoverScreen} options={{ title: "Découvrir", tabBarTestID: "tab-discover" }} />
      <Tab.Screen
        name="Matches"
        component={MatchesScreen}
        options={{ title: "Matchs", tabBarTestID: "tab-matches", tabBarBadge: unreadChats > 0 ? unreadChats : undefined }}
      />
      <Tab.Screen
        name="Notifications"
        component={NotificationsScreen}
        options={{ title: "Activité", tabBarTestID: "tab-activity", tabBarBadge: unreadNotifications > 0 ? unreadNotifications : undefined }}
      />
      <Tab.Screen name="MyProfile" component={MyProfileScreen} options={{ title: "Profil", tabBarTestID: "tab-profile" }} />
    </Tab.Navigator>
  );
}

function SignedIn({ userId }: { userId: string }) {
  const me = useMe();
  if (me.isPending) {
    return <LoadingState />;
  }
  if (me.isError) {
    return (
      <Screen>
        <ErrorState message={errorMessage(me.error)} onRetry={() => void me.refetch()} />
      </Screen>
    );
  }
  if (!me.data.completion.isComplete) {
    return <OnboardingScreen />;
  }
  return (
    <RealtimeProvider userId={userId}>
      <AppStack.Navigator screenOptions={{ headerShown: false, animation: "slide_from_right" }}>
        <AppStack.Screen name="Tabs" component={Tabs} />
        <AppStack.Screen name="ProfileDetail" component={ProfileDetailScreen} options={{ animation: "slide_from_bottom" }} />
        <AppStack.Screen name="Conversation" component={ConversationScreen} />
        <AppStack.Screen name="EditProfile" component={EditProfileScreen} />
        <AppStack.Screen name="Photos" component={PhotosScreen} />
        <AppStack.Screen name="Preferences" component={PreferencesScreen} />
        <AppStack.Screen name="Settings" component={SettingsScreen} />
        <AppStack.Screen name="BlockedUsers" component={BlockedUsersScreen} />
        <AppStack.Screen name="ChangePassword" component={ChangePasswordScreen} />
        <AppStack.Screen name="DeleteAccount" component={DeleteAccountScreen} />
      </AppStack.Navigator>
    </RealtimeProvider>
  );
}

function Offline() {
  const { retry, signOut } = useAuth();
  return (
    <Screen>
      <ErrorState message="Impossible de joindre le serveur. Vérifie ta connexion." onRetry={retry} />
      <Button label="Se déconnecter" variant="ghost" onPress={() => void signOut()} style={{ marginBottom: 24 }} />
    </Screen>
  );
}

export function RootNavigator() {
  const { status, user } = useAuth();
  const theme = useTheme();
  const navTheme = useMemo(() => {
    const base = theme.dark ? DarkTheme : DefaultTheme;
    return {
      ...base,
      colors: {
        ...base.colors,
        background: theme.colors.background,
        card: theme.colors.surface,
        primary: theme.colors.primary,
        text: theme.colors.text,
        border: theme.colors.border
      }
    };
  }, [theme]);

  if (status === "booting") {
    return (
      <Screen>
        <LoadingState />
        <Text variant="caption" tone="subtle" center style={{ marginBottom: 24 }}>
          lueur
        </Text>
      </Screen>
    );
  }
  if (status === "offline") {
    return <Offline />;
  }

  return (
    <NavigationContainer theme={navTheme} documentTitle={{ formatter: () => "Lueur" }}>
      {status === "signedIn" && user ? (
        <SignedIn userId={user.id} />
      ) : (
        <AuthStack.Navigator screenOptions={{ headerShown: false, animation: "slide_from_right" }}>
          <AuthStack.Screen name="Welcome" component={WelcomeScreen} />
          <AuthStack.Screen name="Register" component={RegisterScreen} />
          <AuthStack.Screen name="Login" component={LoginScreen} />
          <AuthStack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
        </AuthStack.Navigator>
      )}
    </NavigationContainer>
  );
}
