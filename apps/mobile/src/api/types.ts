// Types mirroring the Go API responses.

export type Gender = "woman" | "man" | "nonbinary";

export type AuthUser = {
  id: string;
  email: string;
  isDemo: boolean;
  profileComplete: boolean;
  createdAt: string;
};

export type AuthSession = {
  accessToken: string;
  refreshToken: string;
  user: AuthUser;
};

export type Interest = { id: number; slug: string; label: string };

export type Photo = { id: string; url: string; width: number; height: number; position: number };

export type PublicProfile = {
  id: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  distanceKm: number | null;
  isDemo: boolean;
  interests: Interest[];
  photos: Photo[];
};

export type OwnProfile = {
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  hasLocation: boolean;
  discoverable: boolean;
  showDistance: boolean;
  interests: Interest[];
  photos: Photo[];
  updatedAt: string;
};

export type Preferences = {
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
};

export type MyProfile = {
  profile: OwnProfile | null;
  preferences: Preferences;
  complete: boolean;
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  interestIds: number[];
};

export type MatchSummary = {
  id: string;
  conversationId: string;
  createdAt: string;
  profile: PublicProfile;
};

export type SwipeResult = { matched: boolean; match?: MatchSummary };

export type ChatPeer = { id: string; firstName: string; age: number; photoUrl: string; isDemo: boolean };

export type Message = {
  id: string;
  conversationId: string;
  senderId: string;
  body: string;
  createdAt: string;
};

export type Conversation = {
  id: string;
  matchId: string;
  matchedAt: string;
  peer: ChatPeer;
  lastMessage: Message | null;
  unreadCount: number;
  peerLastReadAt: string | null;
  sortAt: string;
};

export type ConversationsPage = { conversations: Conversation[]; nextCursor: string | null };

export type MessagesPage = { messages: Message[]; nextCursor: string | null; peerLastReadAt: string | null };

export type ReadReceipt = { conversationId: string; userId: string; readAt: string };

export type AppNotification = {
  id: string;
  type: "match" | "system";
  title: string;
  body: string;
  data: Record<string, string>;
  isRead: boolean;
  createdAt: string;
  readAt?: string;
};

export type NotificationsPage = { notifications: AppNotification[]; hasMore: boolean };

export type Badges = { unreadNotifications: number; unreadConversations: number };

export type BlockedUser = { id: string; firstName: string; photoUrl: string; blockedAt: string };

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";
