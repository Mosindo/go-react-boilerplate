import React from "react";
import { NavigationContainer } from "@react-navigation/native";
import { createNativeStackNavigator } from "@react-navigation/native-stack";
import { createBottomTabNavigator } from "@react-navigation/bottom-tabs";
import { Ionicons } from "@expo/vector-icons";
import { useAuth } from "../hooks/useAuth";
import { useConversations, useMyProfile, useNotifications } from "../hooks/queries";
import { RealtimeBridge } from "../realtime/RealtimeBridge";
import { ErrorView, LoadingView } from "../shared/feedback";
import { SafeAreaLayout } from "../shared/layout";
import { colors, spacing } from "../shared/ui";
import ForgotPasswordScreen from "../screens/auth/ForgotPasswordScreen";
import LoginScreen from "../screens/auth/LoginScreen";
import RegisterScreen from "../screens/auth/RegisterScreen";
import WelcomeScreen from "../screens/auth/WelcomeScreen";
import ActivityScreen from "../screens/ActivityScreen";
import BlockedUsersScreen from "../screens/BlockedUsersScreen";
import ChangePasswordScreen from "../screens/ChangePasswordScreen";
import ChatScreen from "../screens/ChatScreen";
import DeleteAccountScreen from "../screens/DeleteAccountScreen";
import DiscoverScreen from "../screens/DiscoverScreen";
import EditPhotosScreen from "../screens/EditPhotosScreen";
import EditProfileScreen from "../screens/EditProfileScreen";
import MatchesScreen from "../screens/MatchesScreen";
import MeScreen from "../screens/MeScreen";
import OnboardingScreen from "../screens/OnboardingScreen";
import PreferencesScreen from "../screens/PreferencesScreen";
import ProfileViewScreen from "../screens/ProfileViewScreen";
import ReportScreen from "../screens/ReportScreen";
import SettingsScreen from "../screens/SettingsScreen";
import { navigationTheme, stackScreenOptions } from "./theme";
import type { AppStackParamList, AuthStackParamList, TabParamList } from "./types";

const AuthStack = createNativeStackNavigator<AuthStackParamList>();
const AppStack = createNativeStackNavigator<AppStackParamList>();
const Tab = createBottomTabNavigator<TabParamList>();

type IconName = React.ComponentProps<typeof Ionicons>["name"];
const TAB_ICONS: Record<keyof TabParamList, [IconName, IconName]> = {
  Discover: ["flame", "flame-outline"],
  Matches: ["chatbubbles", "chatbubbles-outline"],
  Activity: ["notifications", "notifications-outline"],
  Me: ["person-circle", "person-circle-outline"]
};

function Tabs() {
  const conversations = useConversations();
  const notifications = useNotifications();
  const unreadMessages = (conversations.data?.pages ?? []).reduce(
    (sum, page) => sum + page.conversations.reduce((acc, c) => acc + (c.unreadCount > 0 ? 1 : 0), 0),
    0
  );
  const unreadNotifications = notifications.data?.pages[0]?.unreadCount ?? 0;

  return (
    <Tab.Navigator
      screenOptions={({ route }) => ({
        headerShown: false,
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.textSubtle,
        tabBarStyle: {
          backgroundColor: colors.backgroundElevated,
          borderTopColor: colors.border,
          height: 64,
          paddingBottom: spacing.sm,
          paddingTop: spacing.xs
        },
        tabBarLabelStyle: { fontSize: 11, fontWeight: "600" },
        tabBarIcon: ({ color, focused, size }) => (
          <Ionicons color={color} name={TAB_ICONS[route.name][focused ? 0 : 1]} size={size} />
        )
      })}
    >
      <Tab.Screen component={DiscoverScreen} name="Discover" options={{ title: "Découvrir", tabBarTestID: "tab-discover" }} />
      <Tab.Screen
        component={MatchesScreen}
        name="Matches"
        options={{ title: "Messages", tabBarTestID: "tab-matches", tabBarBadge: unreadMessages > 0 ? unreadMessages : undefined }}
      />
      <Tab.Screen
        component={ActivityScreen}
        name="Activity"
        options={{ title: "Activité", tabBarTestID: "tab-activity", tabBarBadge: unreadNotifications > 0 ? unreadNotifications : undefined }}
      />
      <Tab.Screen component={MeScreen} name="Me" options={{ title: "Profil", tabBarTestID: "tab-me" }} />
    </Tab.Navigator>
  );
}

function SignedInApp({ userId }: { userId: string }) {
  const myProfile = useMyProfile();

  if (myProfile.isLoading) {
    return <LoadingView fullScreen label="Préparation de votre espace…" />;
  }
  if (myProfile.isError || !myProfile.data) {
    return (
      <SafeAreaLayout style={{ justifyContent: "center", padding: spacing.xl }}>
        <ErrorView message="Impossible de charger votre profil." onAction={() => void myProfile.refetch()} />
      </SafeAreaLayout>
    );
  }
  if (!myProfile.data.onboarding.complete) {
    return <OnboardingScreen profile={myProfile.data} />;
  }

  return (
    <>
      <RealtimeBridge currentUserId={userId} />
      <AppStack.Navigator screenOptions={stackScreenOptions}>
        <AppStack.Screen component={Tabs} name="Tabs" options={{ headerShown: false }} />
        <AppStack.Screen component={ChatScreen} name="Chat" options={{ title: "" }} />
        <AppStack.Screen component={ProfileViewScreen} name="ProfileView" options={{ title: "Profil" }} />
        <AppStack.Screen component={EditProfileScreen} name="EditProfile" options={{ title: "Modifier le profil" }} />
        <AppStack.Screen component={EditPhotosScreen} name="EditPhotos" options={{ title: "Mes photos" }} />
        <AppStack.Screen component={PreferencesScreen} name="Preferences" options={{ title: "Préférences" }} />
        <AppStack.Screen component={SettingsScreen} name="Settings" options={{ title: "Paramètres" }} />
        <AppStack.Screen component={BlockedUsersScreen} name="BlockedUsers" options={{ title: "Membres bloqués" }} />
        <AppStack.Screen component={ChangePasswordScreen} name="ChangePassword" options={{ title: "Mot de passe" }} />
        <AppStack.Screen component={DeleteAccountScreen} name="DeleteAccount" options={{ title: "Supprimer mon compte" }} />
        <AppStack.Screen component={ReportScreen} name="Report" options={{ title: "Signaler", presentation: "modal" }} />
      </AppStack.Navigator>
    </>
  );
}

function AuthFlow() {
  return (
    <AuthStack.Navigator screenOptions={stackScreenOptions}>
      <AuthStack.Screen component={WelcomeScreen} name="Welcome" options={{ headerShown: false }} />
      <AuthStack.Screen component={LoginScreen} name="Login" options={{ title: "Connexion" }} />
      <AuthStack.Screen component={RegisterScreen} name="Register" options={{ title: "Inscription" }} />
      <AuthStack.Screen component={ForgotPasswordScreen} name="ForgotPassword" options={{ title: "Mot de passe oublié" }} />
    </AuthStack.Navigator>
  );
}

export function RootNavigator() {
  const { status, user } = useAuth();

  if (status === "booting") {
    return <LoadingView fullScreen label="Lueur" />;
  }

  return (
    <NavigationContainer theme={navigationTheme}>
      {status === "signedIn" && user ? <SignedInApp key={user.id} userId={user.id} /> : <AuthFlow />}
    </NavigationContainer>
  );
}
