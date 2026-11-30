import type { NavigatorScreenParams } from "@react-navigation/native";
import type { MatchSummary } from "../api/types";

export type TabParamList = {
  Discover: undefined;
  Likes: undefined;
  Matches: undefined;
  Me: undefined;
};

export type RootStackParamList = {
  Welcome: undefined;
  Login: undefined;
  Register: undefined;
  ForgotPassword: undefined;
  Onboarding: undefined;
  Tabs: NavigatorScreenParams<TabParamList> | undefined;
  Chat: { matchId: string };
  Profile: { userId: string; canSwipe?: boolean };
  EditProfile: undefined;
  Settings: undefined;
  Notifications: undefined;
  BlockedUsers: undefined;
  DeleteAccount: undefined;
  Report: { userId: string; firstName: string };
  Match: { match: MatchSummary };
};

declare global {
  namespace ReactNavigation {
    // eslint-disable-next-line @typescript-eslint/no-empty-object-type
    interface RootParamList extends RootStackParamList {}
  }
}
