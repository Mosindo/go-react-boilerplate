// Mirrors docs/API.md. Keep in sync with the Go API.

export type Gender = "woman" | "man" | "nonbinary";

export const GENDERS: readonly Gender[] = ["woman", "man", "nonbinary"];

export type Me = {
  id: string;
  email: string;
  createdAt: string;
  profileCompleted: boolean;
};

export type AuthResponse = {
  accessToken: string;
  refreshToken: string;
  user: Me;
};

export type Interest = {
  id: number;
  slug: string;
  label: string;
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
  minAge: number;
  maxAge: number;
  maxDistanceKm: number;
};

export type Privacy = {
  isVisible: boolean;
  showDistance: boolean;
};

export type MyProfile = {
  userId: string;
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  city: string;
  hasLocation: boolean;
  interests: Interest[];
  photos: Photo[];
  preferences: Preferences;
  privacy: Privacy;
  completed: boolean;
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  city: string;
  interestIds: number[];
};

export type PublicProfile = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  city: string;
  distanceKm: number | null;
  interests: Interest[];
  sharedInterestIds: number[];
  photos: Photo[];
  isDemo: boolean;
};

export type MatchUser = {
  userId: string;
  firstName: string;
  age: number;
  photo: Photo | null;
  isDemo: boolean;
};

export type Message = {
  id: string;
  matchId: string;
  senderUserId: string;
  body: string;
  createdAt: string;
  read: boolean;
};

export type MatchSummary = {
  id: string;
  createdAt: string;
  user: MatchUser;
  lastMessage: Message | null;
  unreadCount: number;
};

export type SwipeAction = "like" | "pass";

export type SwipeResult = {
  matched: boolean;
  match: MatchSummary | null;
};

export type MessagesPage = {
  messages: Message[];
  hasMore: boolean;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  createdAt: string;
};

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";

export type Notification = {
  id: string;
  type: "match" | "message";
  title: string;
  body: string;
  data: { matchId?: string; userId?: string };
  isRead: boolean;
  createdAt: string;
};

export type NotificationsPage = {
  notifications: Notification[];
  unreadCount: number;
};

export type ForgotPasswordResponse = {
  status: string;
  devResetCode?: string;
};

export type RealtimeTicket = {
  ticket: string;
  expiresAt: string;
};

export type RealtimeEvent =
  | { type: "message.created"; data: Message }
  | { type: "messages.read"; data: { matchId: string; readerUserId: string; readAt: string } }
  | { type: "match.created"; data: MatchSummary }
  | { type: "match.removed"; data: { matchId: string } }
  | { type: "notification.created"; data: Notification };
