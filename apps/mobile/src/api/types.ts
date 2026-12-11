export type Gender = "woman" | "man" | "nonbinary";

export const GENDER_LABELS: Record<Gender, string> = {
  woman: "Femme",
  man: "Homme",
  nonbinary: "Non-binaire"
};

export const GENDERS: Gender[] = ["woman", "man", "nonbinary"];

export type AuthUser = {
  id: string;
  email: string;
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
};

export type Photo = {
  id: string;
  url: string;
  position: number;
  width: number;
  height: number;
};

export type OwnProfile = {
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  heightCm: number | null;
  city: string;
  hasLocation: boolean;
};

export type Preferences = {
  interestedIn: Gender[];
  minAge: number;
  maxAge: number;
  maxDistanceKm: number;
  discoverable: boolean;
  showDistance: boolean;
  readReceipts: boolean;
};

export type MyProfile = {
  profile: OwnProfile | null;
  photos: Photo[];
  interests: Interest[];
  preferences: Preferences;
  onboarding: {
    profile: boolean;
    photos: boolean;
    location: boolean;
    complete: boolean;
  };
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  heightCm: number | null;
  city: string;
  interestIds: number[];
};

export type PublicProfile = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  heightCm: number | null;
  city: string;
  distanceKm: number | null;
  isDemo: boolean;
  photos: Photo[];
  interests: { id: number; label: string; shared: boolean }[];
};

export type MatchSummary = {
  id: string;
  createdAt: string;
  user: { userId: string; firstName: string; photoUrl: string | null };
};

export type SwipeAction = "like" | "pass";

export type SwipeResult = {
  action: SwipeAction;
  match: MatchSummary | null;
};

export type Message = {
  id: string;
  matchId: string;
  senderId: string;
  body: string;
  createdAt: string;
  readAt: string | null;
};

export type Conversation = {
  matchId: string;
  matchedAt: string;
  user: { userId: string; firstName: string; age: number; photoUrl: string | null };
  lastMessage: Message | null;
  unreadCount: number;
};

export type ConversationsPage = {
  conversations: Conversation[];
  nextOffset: number | null;
};

export type MessagesPage = {
  messages: Message[];
  hasMore: boolean;
};

export type AppNotification = {
  id: string;
  type: "match" | "message" | string;
  title: string;
  body: string;
  data: Record<string, string>;
  isRead: boolean;
  createdAt: string;
  readAt?: string;
};

export type NotificationsPage = {
  notifications: AppNotification[];
  unreadCount: number;
  nextOffset: number | null;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  blockedAt: string;
};

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";

export const REPORT_REASONS: { value: ReportReason; label: string }[] = [
  { value: "fake_profile", label: "Faux profil" },
  { value: "inappropriate_content", label: "Contenu inapproprié" },
  { value: "harassment", label: "Harcèlement ou propos offensants" },
  { value: "spam", label: "Spam ou arnaque" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre" }
];
