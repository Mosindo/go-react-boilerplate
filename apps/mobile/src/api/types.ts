import type { Gender } from "../utils/format";

export type AccountUser = {
  id: string;
  email: string;
  createdAt: string;
};

export type AuthSession = {
  accessToken: string;
  refreshToken: string;
  user: AccountUser;
};

export type Interest = { slug: string; label: string };

export type Photo = {
  id: string;
  url: string;
  width: number;
  height: number;
  position: number;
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

export type OwnProfile = {
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  interests: Interest[];
  hasLocation: boolean;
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
  profile: OwnProfile | null;
  preferences: Preferences | null;
  settings: Settings;
  photos: Photo[];
  onboarding: {
    hasProfile: boolean;
    hasPreferences: boolean;
    hasPhoto: boolean;
    complete: boolean;
  };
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

export type SwipeAction = "like" | "pass";

export type Match = {
  id: string;
  conversationId: string;
  user: ProfileCard;
};

export type SwipeResult = {
  matched: boolean;
  match: Match | null;
};

export type ConversationUser = {
  userId: string;
  firstName: string;
  age: number;
  photoUrl: string | null;
};

export type MessagePreview = {
  id: string;
  senderId: string;
  body: string;
  createdAt: string;
};

export type Conversation = {
  id: string;
  matchId: string;
  matchedAt: string;
  user: ConversationUser;
  lastMessage: MessagePreview | null;
  unreadCount: number;
};

export type ConversationsPage = {
  conversations: Conversation[];
  nextCursor: string | null;
};

export type Message = {
  id: string;
  conversationId: string;
  senderId: string;
  body: string;
  clientMessageId: string | null;
  createdAt: string;
  /** Client-only state for optimistic sends. */
  pending?: boolean;
  failed?: boolean;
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
  data: { matchId?: string; conversationId?: string };
  isRead: boolean;
  createdAt: string;
};

export type NotificationsPage = {
  notifications: AppNotification[];
  unreadCount: number;
  nextCursor: string | null;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  photoUrl: string | null;
  blockedAt: string;
};

export const REPORT_REASONS = [
  { value: "fake_profile", label: "Faux profil" },
  { value: "inappropriate_content", label: "Contenu inapproprié" },
  { value: "harassment", label: "Harcèlement ou insultes" },
  { value: "spam", label: "Spam ou arnaque" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre" }
] as const;

export type ReportReason = (typeof REPORT_REASONS)[number]["value"];
