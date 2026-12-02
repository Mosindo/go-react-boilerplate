// DTOs returned by the Lueur API. Keep in sync with services/api/internal/features/*/model.go.

export type Gender = "woman" | "man" | "nonbinary";

export type AccountUser = {
  id: string;
  email: string;
  createdAt: string;
  onboardingComplete: boolean;
};

export type AuthResponse = {
  accessToken: string;
  refreshToken: string;
  user: AccountUser;
};

export type Interest = { id: number; slug: string; label: string };

export type Photo = { id: string; url: string; position: number; width: number; height: number };

export type PublicProfile = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  city: string;
  distanceKm: number | null;
  recentlyActive: boolean;
  isDemo: boolean;
  interests: Interest[];
  photos: Photo[];
};

export type Preferences = {
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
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
  isVisible: boolean;
  showDistance: boolean;
  interests: Interest[];
  photos: Photo[];
  preferences: Preferences | null;
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  city: string;
  interestIds: number[];
};

export type SwipeAction = "like" | "pass";

export type SwipeResult = {
  matched: boolean;
  match?: { matchId: string; conversationId: string; createdAt: string };
  profile?: PublicProfile;
};

export type ReceivedLike = { likedAt: string; profile: PublicProfile };

export type Message = {
  id: string;
  conversationId: string;
  senderUserId: string;
  body: string;
  createdAt: string;
};

export type Conversation = {
  id: string;
  matchId: string;
  matchedAt: string;
  peer: PublicProfile;
  lastMessage: Message | null;
  unreadCount: number;
  peerLastReadAt: string | null;
};

export type MessagesPage = {
  messages: Message[];
  nextCursor?: string;
  peerLastReadAt: string | null;
};

export type AppNotification = {
  id: string;
  type: "match" | "like" | "system";
  title: string;
  body: string;
  data: { matchId?: string; conversationId?: string; userId?: string };
  readAt: string | null;
  createdAt: string;
};

export type Badges = { unreadNotifications: number; unreadMessages: number; likesReceived: number };

export type BlockedUser = { userId: string; firstName: string; blockedAt: string };

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "scam" | "underage" | "other";

export type Paginated<K extends string, T> = { [key in K]: T[] } & { nextCursor?: string };
