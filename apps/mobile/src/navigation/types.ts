import type { NavigatorScreenParams } from "@react-navigation/native";

export type AuthStackParamList = {
  Welcome: undefined;
  SignIn: undefined;
  SignUp: undefined;
  ForgotPassword: { email?: string } | undefined;
};

export type MainTabParamList = {
  Discover: undefined;
  Matches: undefined;
  Activity: undefined;
  Me: undefined;
};

export type AppStackParamList = {
  Tabs: NavigatorScreenParams<MainTabParamList>;
  Chat: { matchId: string };
  ProfileDetail: { userId: string; matchId?: string };
  EditProfile: undefined;
  EditPhotos: undefined;
  Preferences: undefined;
  Privacy: undefined;
  Account: undefined;
};
