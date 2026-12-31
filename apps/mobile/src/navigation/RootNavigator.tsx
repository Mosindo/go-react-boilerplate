import { Ionicons } from "@expo/vector-icons";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { DarkTheme, DefaultTheme, NavigationContainer, useNavigation, type Theme as NavTheme } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import React, { useEffect, useMemo } from "react";
import { Platform } from "react-native";
import { MatchModal } from "../components/MatchModal";
import { showMatch } from "../components/matchStore";
import { useAuth } from "../hooks/useAuth";
import { useLikes, useUnreadMessages } from "../hooks/queries";
import { useRealtimeSync } from "../hooks/useRealtimeSync";
import ForgotPasswordScreen from "../screens/auth/ForgotPasswordScreen";
import LoginScreen from "../screens/auth/LoginScreen";
import RegisterScreen from "../screens/auth/RegisterScreen";
import WelcomeScreen from "../screens/auth/WelcomeScreen";
import ChatScreen from "../screens/chat/ChatScreen";
import ConversationsScreen from "../screens/chat/ConversationsScreen";
import DiscoverScreen from "../screens/discover/DiscoverScreen";
import ProfileDetailScreen from "../screens/discover/ProfileDetailScreen";
import GuidelinesScreen from "../screens/legal/GuidelinesScreen";
import LikesScreen from "../screens/likes/LikesScreen";
import BlockedUsersScreen from "../screens/me/BlockedUsersScreen";
import ChangePasswordScreen from "../screens/me/ChangePasswordScreen";
import DeleteAccountScreen from "../screens/me/DeleteAccountScreen";
import EndedMatchesScreen from "../screens/me/EndedMatchesScreen";
import EditProfileScreen from "../screens/me/EditProfileScreen";
import InterestsScreen from "../screens/me/InterestsScreen";
import MeScreen from "../screens/me/MeScreen";
import PhotosScreen from "../screens/me/PhotosScreen";
import PreferencesScreen from "../screens/me/PreferencesScreen";
import PrivacyScreen from "../screens/me/PrivacyScreen";
import NotificationsScreen from "../screens/notifications/NotificationsScreen";
import OnboardingScreen from "../screens/onboarding/OnboardingScreen";
import { onPushOpened, registerPush } from "../push";
import { useTheme } from "../theme";
import { networkErrorMessage } from "../api/client";
import { Button, ErrorState, LoadingState, Screen } from "../ui";
import type { AuthStackParamList, MainStackParamList, TabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const MainStack = createNativeStackNavigator<MainStackParamList>();
const OnboardingStack = createNativeStackNavigator();
const Tabs = createBottomTabNavigator<TabParamList>();

const tabIcons: Record<keyof TabParamList, [keyof typeof Ionicons.glyphMap, keyof typeof Ionicons.glyphMap]> = {
  Discover: ["compass", "compass-outline"],
  Likes: ["heart", "heart-outline"],
  Messages: ["chatbubbles", "chatbubbles-outline"],
  MeTab: ["person-circle", "person-circle-outline"]
};

function MainTabs() {
  const { colors } = useTheme();
  const unreadMessages = useUnreadMessages();
  const likes = useLikes();
  const likesCount = likes.data?.pages[0]?.items.length ?? 0;

  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: [
          { backgroundColor: colors.surface, borderTopColor: colors.border },
          Platform.OS === "web" ? { height: 70, paddingTop: 6, paddingBottom: 8 } : null
        ],
        tabBarLabelStyle: { fontWeight: "600", fontSize: 11 },
        tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.onPrimary, fontSize: 11 },
        tabBarIcon: ({ focused, color, size }) => <Ionicons name={tabIcons[route.name][focused ? 0 : 1]} size={size} color={color} />
      })}
    >
      <Tabs.Screen name="Discover" component={DiscoverScreen} options={{ title: "Découvrir", tabBarButtonTestID: "tab-discover" }} />
      <Tabs.Screen
        name="Likes"
        component={LikesScreen}
        options={{
          title: "Likes",
          tabBarBadge: likesCount > 0 ? (likesCount > 9 ? "9+" : likesCount) : undefined,
          tabBarButtonTestID: "tab-likes"
        }}
      />
      <Tabs.Screen
        name="Messages"
        component={ConversationsScreen}
        options={{ title: "Messages", tabBarBadge: unreadMessages > 0 ? unreadMessages : undefined, tabBarButtonTestID: "tab-messages" }}
      />
      <Tabs.Screen name="MeTab" component={MeScreen} options={{ title: "Moi", tabBarButtonTestID: "tab-me" }} />
    </Tabs.Navigator>
  );
}

function SignedInApp() {
  const { me } = useAuth();
  const navigation = useNavigation();
  useRealtimeSync(me?.id ?? null, showMatch);

  useEffect(() => {
    void registerPush();
    return onPushOpened((target) => {
      if (target.screen === "Chat") {
        navigation.navigate("Chat", { conversationId: target.conversationId });
      } else {
        navigation.navigate("Tabs", { screen: "Likes" });
      }
    });
  }, [navigation]);

  return (
    <>
      <MainStack.Navigator screenOptions={{ headerShown: false }}>
        <MainStack.Screen name="Tabs" component={MainTabs} />
        <MainStack.Screen name="ProfileDetail" component={ProfileDetailScreen} options={{ presentation: "modal" }} />
        {/* One screen per conversation: a push opened from a chat must not carry its draft to another person. */}
        <MainStack.Screen name="Chat" component={ChatScreen} getId={({ params }) => params.conversationId} />
        <MainStack.Screen name="Notifications" component={NotificationsScreen} />
        <MainStack.Screen name="EditProfile" component={EditProfileScreen} />
        <MainStack.Screen name="Photos" component={PhotosScreen} />
        <MainStack.Screen name="Interests" component={InterestsScreen} />
        <MainStack.Screen name="Preferences" component={PreferencesScreen} />
        <MainStack.Screen name="Privacy" component={PrivacyScreen} />
        <MainStack.Screen name="BlockedUsers" component={BlockedUsersScreen} />
        <MainStack.Screen name="EndedMatches" component={EndedMatchesScreen} />
        <MainStack.Screen name="ChangePassword" component={ChangePasswordScreen} />
        <MainStack.Screen name="DeleteAccount" component={DeleteAccountScreen} />
        <MainStack.Screen name="Guidelines" component={GuidelinesScreen} />
      </MainStack.Navigator>
      <MatchModal />
    </>
  );
}

export function RootNavigator() {
  const { status, me, retry, signOut } = useAuth();
  const theme = useTheme();

  const navTheme = useMemo<NavTheme>(() => {
    const base = theme.dark ? DarkTheme : DefaultTheme;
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
        <LoadingState />
      </Screen>
    );
  }

  if (status === "unreachable") {
    return (
      <Screen testID="unreachable-screen">
        <ErrorState message={networkErrorMessage()} onRetry={retry} />
        <Button label="Se déconnecter" variant="ghost" onPress={() => void signOut()} />
      </Screen>
    );
  }

  return (
    <NavigationContainer theme={navTheme} documentTitle={{ formatter: () => "Meetsme" }}>
      {status === "signedOut" ? (
        <AuthStack.Navigator screenOptions={{ headerShown: false }}>
          <AuthStack.Screen name="Welcome" component={WelcomeScreen} />
          <AuthStack.Screen name="Login" component={LoginScreen} />
          <AuthStack.Screen name="Register" component={RegisterScreen} />
          <AuthStack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
          <AuthStack.Screen name="Guidelines" component={GuidelinesScreen} />
        </AuthStack.Navigator>
      ) : !me?.profileComplete ? (
        <OnboardingStack.Navigator screenOptions={{ headerShown: false }}>
          <OnboardingStack.Screen name="Onboarding" component={OnboardingScreen} />
        </OnboardingStack.Navigator>
      ) : (
        <SignedInApp />
      )}
    </NavigationContainer>
  );
}
