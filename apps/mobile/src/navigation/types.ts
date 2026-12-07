import type { NavigatorScreenParams } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import type { ProfileCard } from "../api/types";

export type TabParamList = {
  Discover: undefined;
  Messages: undefined;
  Activity: undefined;
  Me: undefined;
};

export type RootStackParamList = {
  Welcome: undefined;
  Login: undefined;
  Register: undefined;
  ForgotPassword: { email?: string } | undefined;
  Onboarding: undefined;
  Tabs: NavigatorScreenParams<TabParamList> | undefined;
  ProfileDetail: { userId: string; matchId?: string; conversationId?: string };
  Chat: { conversationId: string; peerName: string; peerUserId?: string; matchId?: string; peerPhotoUrl?: string | null };
  Match: { conversationId: string; matchId: string; profile?: ProfileCard };
  EditProfile: undefined;
  EditPhotos: undefined;
  Preferences: undefined;
  Settings: undefined;
  Blocked: undefined;
  Report: { userId: string; firstName: string };
  ChangePassword: undefined;
  DeleteAccount: undefined;
};

export type RootScreenProps<T extends keyof RootStackParamList> = NativeStackScreenProps<RootStackParamList, T>;

declare global {
  namespace ReactNavigation {
    // eslint-disable-next-line @typescript-eslint/no-empty-object-type
    interface RootParamList extends RootStackParamList {}
  }
}
