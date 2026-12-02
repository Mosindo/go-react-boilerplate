import { Ionicons } from "@expo/vector-icons";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { DarkTheme, DefaultTheme, NavigationContainer, type Theme as NavTheme } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import React, { useMemo } from "react";
import { ForgotPasswordScreen } from "../features/auth/ForgotPasswordScreen";
import { ResetPasswordScreen } from "../features/auth/ResetPasswordScreen";
import { SignInScreen } from "../features/auth/SignInScreen";
import { SignUpScreen } from "../features/auth/SignUpScreen";
import { WelcomeScreen } from "../features/auth/WelcomeScreen";
import { ChatScreen } from "../features/chat/ChatScreen";
import { ConversationsScreen } from "../features/chat/ConversationsScreen";
import { DiscoverScreen } from "../features/discover/DiscoverScreen";
import { MatchScreen } from "../features/discover/MatchScreen";
import { ProfileDetailScreen } from "../features/discover/ProfileDetailScreen";
import { LikesScreen } from "../features/likes/LikesScreen";
import { NotificationsScreen } from "../features/notifications/NotificationsScreen";
import { OnboardingScreen } from "../features/onboarding/OnboardingScreen";
import { BlockedUsersScreen } from "../features/profile/BlockedUsersScreen";
import { ChangePasswordScreen } from "../features/profile/ChangePasswordScreen";
import { DeleteAccountScreen } from "../features/profile/DeleteAccountScreen";
import { EditPhotosScreen } from "../features/profile/EditPhotosScreen";
import { EditProfileScreen } from "../features/profile/EditProfileScreen";
import { MeScreen } from "../features/profile/MeScreen";
import { PreferencesScreen } from "../features/profile/PreferencesScreen";
import { SettingsScreen } from "../features/profile/SettingsScreen";
import { ReportScreen } from "../features/safety/ReportScreen";
import { useAuth } from "../state/AuthProvider";
import { useBadges } from "../state/queries";
import { useTheme } from "../theme";
import type { AppStackParamList, AuthStackParamList, MainTabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const AppStack = createNativeStackNavigator<AppStackParamList>();
const Tabs = createBottomTabNavigator<MainTabParamList>();

const TAB_ICONS: Record<keyof MainTabParamList, [React.ComponentProps<typeof Ionicons>["name"], React.ComponentProps<typeof Ionicons>["name"]]> = {
  Discover: ["flame", "flame-outline"],
  Likes: ["heart", "heart-outline"],
  Chats: ["chatbubbles", "chatbubbles-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function MainTabs() {
  const { colors } = useTheme();
  const badges = useBadges();
  return (
    <Tabs.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: { backgroundColor: colors.surface, borderTopColor: colors.border },
        tabBarLabelStyle: { fontSize: 11, fontWeight: "600" },
        tabBarBadgeStyle: { backgroundColor: colors.primary, color: colors.onPrimary, fontSize: 10 },
        tabBarIcon: ({ focused, color, size }) => <Ionicons name={TAB_ICONS[route.name][focused ? 0 : 1]} size={size} color={color} />
      })}
    >
      <Tabs.Screen name="Discover" component={DiscoverScreen} options={{ title: "Découvrir", tabBarTestID: "tab-discover" }} />
      <Tabs.Screen
        name="Likes"
        component={LikesScreen}
        options={{ title: "Likes", tabBarBadge: badges.data?.likesReceived || undefined, tabBarTestID: "tab-likes" }}
      />
      <Tabs.Screen
        name="Chats"
        component={ConversationsScreen}
        options={{ title: "Messages", tabBarBadge: badges.data?.unreadMessages || undefined, tabBarTestID: "tab-chats" }}
      />
      <Tabs.Screen name="Me" component={MeScreen} options={{ title: "Profil", tabBarTestID: "tab-me" }} />
    </Tabs.Navigator>
  );
}

export function RootNavigator() {
  const { status, user } = useAuth();
  const { colors, scheme } = useTheme();
  const navTheme = useMemo<NavTheme>(() => {
    const base = scheme === "dark" ? DarkTheme : DefaultTheme;
    return {
      ...base,
      colors: {
        ...base.colors,
        background: colors.background,
        card: colors.surface,
        text: colors.text,
        border: colors.border,
        primary: colors.primary,
        notification: colors.primary
      }
    };
  }, [colors, scheme]);

  const signedIn = status === "signedIn" && user;

  return (
    <NavigationContainer theme={navTheme}>
      {!signedIn ? (
        <AuthStack.Navigator screenOptions={{ headerShown: false, animation: "slide_from_right" }}>
          <AuthStack.Screen name="Welcome" component={WelcomeScreen} />
          <AuthStack.Screen name="SignIn" component={SignInScreen} />
          <AuthStack.Screen name="SignUp" component={SignUpScreen} />
          <AuthStack.Screen name="ForgotPassword" component={ForgotPasswordScreen} />
          <AuthStack.Screen name="ResetPassword" component={ResetPasswordScreen} />
        </AuthStack.Navigator>
      ) : !user.onboardingComplete ? (
        <AppStack.Navigator screenOptions={{ headerShown: false }}>
          <AppStack.Screen name="Onboarding" component={OnboardingScreen} />
        </AppStack.Navigator>
      ) : (
        <AppStack.Navigator screenOptions={{ headerShown: false, animation: "slide_from_right" }}>
          <AppStack.Screen name="Tabs" component={MainTabs} />
          <AppStack.Screen name="ProfileDetail" component={ProfileDetailScreen} options={{ presentation: "modal", animation: "slide_from_bottom" }} />
          <AppStack.Screen name="Chat" component={ChatScreen} />
          <AppStack.Screen name="Match" component={MatchScreen} options={{ presentation: "transparentModal", animation: "fade" }} />
          <AppStack.Screen name="Report" component={ReportScreen} options={{ presentation: "modal", animation: "slide_from_bottom" }} />
          <AppStack.Screen name="EditProfile" component={EditProfileScreen} />
          <AppStack.Screen name="EditPhotos" component={EditPhotosScreen} />
          <AppStack.Screen name="Preferences" component={PreferencesScreen} />
          <AppStack.Screen name="Settings" component={SettingsScreen} />
          <AppStack.Screen name="BlockedUsers" component={BlockedUsersScreen} />
          <AppStack.Screen name="ChangePassword" component={ChangePasswordScreen} />
          <AppStack.Screen name="DeleteAccount" component={DeleteAccountScreen} />
          <AppStack.Screen name="Notifications" component={NotificationsScreen} />
        </AppStack.Navigator>
      )}
    </NavigationContainer>
  );
}
