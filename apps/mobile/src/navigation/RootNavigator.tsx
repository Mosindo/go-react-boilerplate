import React, { useEffect } from "react";
import { Ionicons } from "@expo/vector-icons";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { DarkTheme, DefaultTheme, NavigationContainer } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { useQuery } from "@tanstack/react-query";
import { chatApi, discoveryApi } from "../api/endpoints";
import { useAuth } from "../auth/AuthProvider";
import { ForgotPasswordScreen } from "../features/auth/ForgotPasswordScreen";
import { LoginScreen } from "../features/auth/LoginScreen";
import { RegisterScreen } from "../features/auth/RegisterScreen";
import { WelcomeScreen } from "../features/auth/WelcomeScreen";
import { ChatScreen } from "../features/chat/ChatScreen";
import { ConversationsScreen } from "../features/chat/ConversationsScreen";
import { DiscoverScreen } from "../features/discover/DiscoverScreen";
import { MatchScreen } from "../features/discover/MatchScreen";
import { LikesScreen } from "../features/likes/LikesScreen";
import { NotificationsScreen } from "../features/notifications/NotificationsScreen";
import { OnboardingScreen } from "../features/onboarding/OnboardingScreen";
import { EditProfileScreen } from "../features/profile/EditProfileScreen";
import { MeScreen } from "../features/profile/MeScreen";
import { PublicProfileScreen } from "../features/profile/PublicProfileScreen";
import { ReportScreen } from "../features/safety/ReportScreen";
import { BlockedUsersScreen } from "../features/settings/BlockedUsersScreen";
import { DeleteAccountScreen } from "../features/settings/DeleteAccountScreen";
import { SettingsScreen } from "../features/settings/SettingsScreen";
import { queryKeys } from "../lib/queryKeys";
import { onRemoteMatch, useRealtime } from "../realtime/RealtimeProvider";
import { useTheme } from "../theme";
import { Button, ErrorState, Loading, Screen, useFeedback } from "../ui";
import type { RootStackParamList, TabParamList } from "./types";

const Stack = createNativeStackNavigator<RootStackParamList>();
const Tab = createBottomTabNavigator<TabParamList>();

function Tabs() {
  const { colors } = useTheme();
  const { connected } = useRealtime();
  const conversations = useQuery({
    queryKey: queryKeys.conversations,
    queryFn: chatApi.conversations,
    refetchInterval: connected ? false : 30_000
  });
  const likes = useQuery({ queryKey: queryKeys.likes, queryFn: () => discoveryApi.likes(0), refetchInterval: 120_000 });
  const unreadChats = (conversations.data ?? []).reduce((sum, c) => sum + (c.unreadCount > 0 || !c.lastMessage ? 1 : 0), 0);
  const icons: Record<keyof TabParamList, [keyof typeof Ionicons.glyphMap, keyof typeof Ionicons.glyphMap]> = {
    Discover: ["flame", "flame-outline"],
    Likes: ["heart", "heart-outline"],
    Matches: ["chatbubbles", "chatbubbles-outline"],
    Me: ["person-circle", "person-circle-outline"]
  };
  return (
    <Tab.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textMuted,
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border },
        tabBarLabelStyle: { fontSize: 12, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.onPrimary },
        tabBarIcon: ({ focused, color, size }) => <Ionicons color={color} name={icons[route.name][focused ? 0 : 1]} size={size} />
      })}
    >
      <Tab.Screen component={DiscoverScreen} name="Discover" options={{ title: "Découvrir", tabBarButtonTestID: "tab-discover" }} />
      <Tab.Screen
        component={LikesScreen}
        name="Likes"
        options={{ title: "Likes", tabBarBadge: likes.data?.length ? likes.data.length : undefined, tabBarButtonTestID: "tab-likes" }}
      />
      <Tab.Screen
        component={ConversationsScreen}
        name="Matches"
        options={{ title: "Matchs", tabBarBadge: unreadChats || undefined, tabBarButtonTestID: "tab-matches" }}
      />
      <Tab.Screen component={MeScreen} name="Me" options={{ title: "Moi", tabBarButtonTestID: "tab-me" }} />
    </Tab.Navigator>
  );
}

function RemoteMatchToasts() {
  const { toast } = useFeedback();
  useEffect(() => onRemoteMatch((m) => toast(`Nouveau match avec ${m.profile.firstName} !`, "success")), [toast]);
  return null;
}

export function RootNavigator() {
  const { status, user, refreshUser, signOut } = useAuth();
  const { scheme, colors } = useTheme();
  const base = scheme === "dark" ? DarkTheme : DefaultTheme;
  const navTheme = {
    ...base,
    colors: {
      ...base.colors,
      background: colors.background,
      card: colors.surface,
      primary: colors.primary,
      text: colors.text,
      border: colors.border
    }
  };

  if (status === "booting") {
    return <Loading label="Ouverture…" />;
  }
  if (status === "unreachable") {
    return (
      <Screen>
        <ErrorState message="Impossible de joindre le serveur. Vérifiez votre connexion." onRetry={() => void refreshUser()} />
        <Button label="Se déconnecter" onPress={() => void signOut()} variant="ghost" />
      </Screen>
    );
  }

  return (
    <NavigationContainer documentTitle={{ formatter: () => "Lueur" }} theme={navTheme}>
      {status === "signedIn" ? <RemoteMatchToasts /> : null}
      <Stack.Navigator screenOptions={{ headerShown: false, contentStyle: { backgroundColor: colors.background } }}>
        {status !== "signedIn" ? (
          <>
            <Stack.Screen component={WelcomeScreen} name="Welcome" />
            <Stack.Screen component={LoginScreen} name="Login" />
            <Stack.Screen component={RegisterScreen} name="Register" />
            <Stack.Screen component={ForgotPasswordScreen} name="ForgotPassword" />
          </>
        ) : !user?.onboardingComplete ? (
          <Stack.Screen component={OnboardingScreen} name="Onboarding" />
        ) : (
          <>
            <Stack.Screen component={Tabs} name="Tabs" />
            <Stack.Screen component={ChatScreen} name="Chat" />
            <Stack.Screen component={PublicProfileScreen} name="Profile" />
            <Stack.Screen component={EditProfileScreen} name="EditProfile" />
            <Stack.Screen component={SettingsScreen} name="Settings" />
            <Stack.Screen component={NotificationsScreen} name="Notifications" />
            <Stack.Screen component={BlockedUsersScreen} name="BlockedUsers" />
            <Stack.Screen component={DeleteAccountScreen} name="DeleteAccount" />
            <Stack.Screen component={ReportScreen} name="Report" options={{ presentation: "modal" }} />
            <Stack.Screen component={MatchScreen} name="Match" options={{ presentation: "transparentModal", animation: "fade" }} />
          </>
        )}
      </Stack.Navigator>
    </NavigationContainer>
  );
}
