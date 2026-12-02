import type { NavigatorScreenParams } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import type { PublicProfile } from "../api/types";

export type AuthStackParamList = {
  Welcome: undefined;
  SignIn: undefined;
  SignUp: undefined;
  ForgotPassword: undefined;
  ResetPassword: { email: string };
};

export type MainTabParamList = {
  Discover: undefined;
  Likes: undefined;
  Chats: undefined;
  Me: undefined;
};

export type AppStackParamList = {
  Onboarding: undefined;
  Tabs: NavigatorScreenParams<MainTabParamList>;
  ProfileDetail: { userId: string; profile?: PublicProfile; actions?: "swipe" | "none" };
  Chat: { conversationId: string };
  Match: { conversationId: string; profile: PublicProfile };
  Report: { userId: string; firstName: string };
  EditProfile: undefined;
  EditPhotos: undefined;
  Preferences: undefined;
  Settings: undefined;
  BlockedUsers: undefined;
  ChangePassword: undefined;
  DeleteAccount: undefined;
  Notifications: undefined;
};

export type AuthScreenProps<T extends keyof AuthStackParamList> = NativeStackScreenProps<AuthStackParamList, T>;
export type AppScreenProps<T extends keyof AppStackParamList> = NativeStackScreenProps<AppStackParamList, T>;

declare global {
  namespace ReactNavigation {
    // eslint-disable-next-line @typescript-eslint/no-empty-object-type
    interface RootParamList extends AppStackParamList {}
  }
}
