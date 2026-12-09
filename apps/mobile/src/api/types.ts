import type { Gender } from "../lib/format";

export type { Gender };

export type AuthUser = { id: string; email: string; isDemo: boolean; createdAt: string };

export type AuthSession = { accessToken: string; refreshToken: string; user: AuthUser };

export type Interest = { slug: string; label: string };

export type Photo = { id: string; url: string; position: number; width: number; height: number };

export type OwnProfile = {
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  hasLocation: boolean;
  locationUpdatedAt?: string;
};

export type Preferences = {
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
  isDiscoverable: boolean;
  showDistance: boolean;
};

export type Completion = { hasProfile: boolean; hasPreferences: boolean; photoCount: number; isComplete: boolean };

export type OwnProfileResponse = {
  profile: OwnProfile | null;
  preferences: Preferences;
  photos: Photo[];
  interests: Interest[];
  completion: Completion;
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  interests: string[];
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

export type MatchInfo = { matchId: string; conversationId: string; profile: PublicProfile; createdAt: string };

export type SwipeResponse = { matched: boolean; match?: MatchInfo };

export type Message = { id: string; conversationId: string; senderId: string; body: string; createdAt: string };

export type Participant = { userId: string; firstName: string; age: number; photoUrl: string | null; isDemo: boolean };

export type Conversation = {
  id: string;
  matchId: string;
  matchedAt: string;
  other: Participant;
  lastMessage: Message | null;
  unreadCount: number;
  otherLastReadAt: string | null;
};

export type MessagesPage = { messages: Message[]; otherLastReadAt: string | null; nextCursor: string | null };

export type AppNotification = {
  id: string;
  type: "match" | "message";
  body: string;
  isRead: boolean;
  createdAt: string;
  conversationId: string | null;
  actor: { userId: string; firstName: string; photoUrl: string | null } | null;
};

export type NotificationsPage = { notifications: AppNotification[]; unreadCount: number; nextCursor: string | null };

export type BlockedUser = { userId: string; firstName: string; blockedAt: string };

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";
