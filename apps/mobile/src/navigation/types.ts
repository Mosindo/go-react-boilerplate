import type { NavigatorScreenParams } from "@react-navigation/native";

export type AuthStackParamList = {
  Welcome: undefined;
  Login: undefined;
  Register: undefined;
  ForgotPassword: { email?: string } | undefined;
  Guidelines: undefined;
};

export type TabParamList = {
  Discover: undefined;
  Likes: undefined;
  Messages: undefined;
  MeTab: undefined;
};

export type MainStackParamList = {
  Tabs: NavigatorScreenParams<TabParamList> | undefined;
  ProfileDetail: { userId: string; fromLikes?: boolean; preview?: boolean };
  Chat: { conversationId: string };
  Notifications: undefined;
  EditProfile: undefined;
  Photos: undefined;
  Interests: undefined;
  Preferences: undefined;
  Privacy: undefined;
  BlockedUsers: undefined;
  EndedMatches: undefined;
  ChangePassword: undefined;
  DeleteAccount: undefined;
  Guidelines: undefined;
};

declare global {
  namespace ReactNavigation {
    // eslint-disable-next-line @typescript-eslint/no-empty-object-type -- required by React Navigation typing
    interface RootParamList extends MainStackParamList {}
  }
}
