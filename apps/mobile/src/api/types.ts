// Types mirroring the API responses (services/api).

export type Gender = "woman" | "man" | "nonbinary";

export type AuthUser = {
  id: string;
  email: string;
  onboardingComplete: boolean;
  createdAt: string;
};

export type AuthSession = {
  accessToken: string;
  refreshToken: string;
  user: AuthUser;
};

export type Interest = {
  id: number;
  slug: string;
  label: string;
  category: string;
};

export type Photo = {
  id: string;
  url: string;
  thumbUrl: string;
  width: number;
  height: number;
  position: number;
};

export type Preferences = {
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
};

export type Settings = {
  discoverable: boolean;
  showDistance: boolean;
};

export type MyProfile = {
  userId: string;
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  hasLocation: boolean;
  locationUpdatedAt?: string;
  photos: Photo[];
  interests: Interest[];
  preferences: Preferences;
  settings: Settings;
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  interestIds: number[];
  preferences: Preferences;
  settings: Settings;
};

export type PublicProfile = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  distanceKm: number | null;
  isDemo: boolean;
  photos: Photo[];
  interests: Interest[];
};

export type DiscoverProfile = PublicProfile & {
  likedYou: boolean;
  sharedInterests: number;
};

export type DiscoverResponse = {
  profiles: DiscoverProfile[];
  reason?: "photo_required" | "no_more_profiles";
};

export type MatchSummary = {
  id: string;
  profile: PublicProfile;
};

export type SwipeAction = "like" | "pass";

export type SwipeResponse = {
  matched: boolean;
  match?: MatchSummary;
};

export type LikeReceived = PublicProfile & { likedAt: string };

export type Message = {
  id: string;
  matchId: string;
  senderId: string;
  body: string;
  createdAt: string;
};

export type Conversation = {
  matchId: string;
  matchedAt: string;
  profile: PublicProfile;
  lastMessage: Message | null;
  unreadCount: number;
  otherLastReadAt: string | null;
};

export type MessagesPage = {
  messages: Message[];
  nextCursor: string | null;
};

export type AppNotification = {
  id: string;
  type: "match" | "like" | string;
  title: string;
  body: string;
  data: Record<string, string>;
  readAt: string | null;
  createdAt: string;
};

export type NotificationsPage = {
  notifications: AppNotification[];
  nextCursor: string | null;
  unreadCount: number;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  blockedAt: string;
};

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "scam" | "underage" | "other";

export type RealtimeEvent =
  | { type: "message.new"; data: Message }
  | { type: "conversation.read"; data: { matchId: string; userId: string; readAt: string } }
  | { type: "match.new"; data: MatchSummary }
  | { type: "match.removed"; data: { matchId: string } }
  | { type: "notification.new"; data: AppNotification };
