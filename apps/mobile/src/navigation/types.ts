import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import type { ProfileCard } from "../api/types";

export type AuthStackParamList = {
  Welcome: undefined;
  Login: undefined;
  Register: undefined;
  ForgotPassword: undefined;
  ResetPassword: { email: string };
};

export type MainTabParamList = {
  Discover: undefined;
  Matches: undefined;
  Notifications: undefined;
  Me: undefined;
};

export type MainStackParamList = {
  Tabs: undefined;
  Chat: { matchId: string; userId: string; firstName: string; photoUrl?: string };
  ProfileDetail: { userId: string; card?: ProfileCard; fromDiscovery?: boolean };
  EditProfile: undefined;
  Photos: undefined;
  Preferences: undefined;
  Settings: undefined;
  Blocked: undefined;
};

export type AuthScreenProps<T extends keyof AuthStackParamList> = NativeStackScreenProps<AuthStackParamList, T>;
export type MainScreenProps<T extends keyof MainStackParamList> = NativeStackScreenProps<MainStackParamList, T>;
