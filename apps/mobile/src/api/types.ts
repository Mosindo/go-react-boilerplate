import type { Gender } from "../domain/format";

export type User = {
  id: string;
  email: string;
  isDemo: boolean;
  createdAt: string;
};

export type AuthResponse = {
  accessToken: string;
  refreshToken: string;
  user: User;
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
  position: number;
  width: number;
  height: number;
};

export type Preferences = {
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
};

export type Privacy = {
  isVisible: boolean;
  showDistance: boolean;
};

export type OwnProfile = {
  userId: string;
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  hasLocation: boolean;
  privacy: Privacy;
  preferences: Preferences;
  interests: Interest[];
  photos: Photo[];
  isComplete: boolean;
  updatedAt: string;
};

export type ProfileCard = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  distanceKm: number | null;
  interests: Interest[];
  photos: Photo[];
  isDemo: boolean;
};

export type SwipeAction = "like" | "pass";

export type SwipeResult = {
  matched: boolean;
  match: { id: string; profile: ProfileCard } | null;
};

export type Match = {
  id: string;
  createdAt: string;
  user: {
    userId: string;
    firstName: string;
    age: number;
    photoUrl: string;
    isDemo: boolean;
  };
  lastMessage: { body: string; senderId: string; createdAt: string } | null;
  unreadCount: number;
  otherLastReadAt: string | null;
};

export type Message = {
  id: string;
  matchId: string;
  senderId: string;
  body: string;
  createdAt: string;
};

export type MessagesPage = {
  messages: Message[];
  hasMore: boolean;
  otherLastReadAt: string | null;
};

export type AppNotification = {
  id: string;
  type: "match" | "message";
  title: string;
  body: string;
  data: { matchId?: string; userId?: string; firstName?: string };
  isRead: boolean;
  createdAt: string;
  readAt: string | null;
};

export type NotificationsPage = {
  notifications: AppNotification[];
  unreadCount: number;
  hasMore: boolean;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  blockedAt: string;
};

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";
