import type { Gender } from "../lib/format";

export type Interest = { slug: string; label: string };

export type Photo = {
  id: string;
  url: string;
  position: number;
  width: number;
  height: number;
};

export type Account = { id: string; email: string; createdAt: string };

export type OwnProfile = {
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  city: string | null;
  hasLocation: boolean;
  isDiscoverable: boolean;
  showDistance: boolean;
  interests: Interest[];
};

export type Preferences = {
  interestedIn: Gender[];
  minAge: number;
  maxAge: number;
  maxDistanceKm: number;
};

export type Me = {
  user: Account;
  profile: OwnProfile | null;
  preferences: Preferences | null;
  photos: Photo[];
  isComplete: boolean;
};

export type PublicProfile = {
  id: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  city: string | null;
  distanceKm: number | null;
  interests: Interest[];
  photos: Photo[];
  isDemo: boolean;
};

export type SwipeDirection = "like" | "pass";

export type MatchCreated = { id: string; user: PublicProfile; createdAt: string };

export type SwipeResult = { direction: SwipeDirection; matched: boolean; match?: MatchCreated };

export type ReceivedLike = { profile: PublicProfile; likedAt: string };

export type Message = {
  id: string;
  matchId: string;
  senderId: string;
  body: string;
  createdAt: string;
};

export type Match = {
  id: string;
  user: PublicProfile;
  createdAt: string;
  lastMessage: Message | null;
  unreadCount: number;
  otherLastReadAt: string | null;
};

export type Page<T> = { items: T[]; nextCursor: string | null };

export type MessagesPage = {
  messages: Message[];
  nextCursor: string | null;
  otherLastReadAt: string | null;
};

export type AppNotification = {
  id: string;
  type: "like" | "match";
  title: string;
  body: string;
  data: Record<string, string>;
  isRead: boolean;
  createdAt: string;
};

export type BlockedUser = { userId: string; firstName: string; photoUrl: string | null; blockedAt: string };

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";

export type AuthSession = {
  accessToken: string;
  refreshToken: string;
  user: Account;
};
