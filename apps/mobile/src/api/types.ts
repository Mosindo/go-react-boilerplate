// Types mirroring the Go API responses (services/api/internal/features/*/model.go).

export type Gender = "woman" | "man" | "nonbinary";

export type AuthUser = {
  id: string;
  email: string;
  organizationId: string;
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
  position: number;
};

export type Preferences = {
  interestedIn: Gender[];
  minAge: number;
  maxAge: number;
  maxDistanceKm: number;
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
  isVisible: boolean;
  showDistance: boolean;
  interests: Interest[];
  photos: Photo[];
  preferences: Preferences;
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

export type UpsertProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  interestIds: number[];
};

export type SwipeAction = "like" | "pass";

export type MatchInfo = {
  id: string;
  user: ProfileCard;
  createdAt: string;
};

export type SwipeResponse = {
  action: SwipeAction;
  matched: boolean;
  match?: MatchInfo;
};

export type ChatUser = {
  userId: string;
  firstName: string;
  photoUrl: string | null;
};

export type Conversation = {
  matchId: string;
  user: ChatUser;
  matchedAt: string;
  lastMessage: {
    id: string;
    senderUserId: string;
    content: string;
    createdAt: string;
  } | null;
  unreadCount: number;
};

export type ConversationsResponse = {
  chats: Conversation[];
  totalUnread: number;
};

export type Message = {
  id: string;
  senderUserId: string;
  content: string;
  createdAt: string;
};

export type MessagesResponse = {
  messages: Message[];
  hasMore: boolean;
  otherLastReadAt: string | null;
};

export type AppNotification = {
  id: string;
  type: string;
  title: string;
  body: string;
  data: Record<string, string>;
  isRead: boolean;
  createdAt: string;
  readAt?: string;
};

export type NotificationsResponse = {
  notifications: AppNotification[];
  unreadCount: number;
  nextCursor: string | null;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  blockedAt: string;
};

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";

export type RealtimeEvent =
  | { type: "ready" }
  | { type: "message.created"; data: { userId: string; message: Message } }
  | { type: "message.read"; data: { userId: string; readAt: string } }
  | { type: "match.created"; data: MatchInfo }
  | { type: "match.ended"; data: { userId: string } }
  | { type: "notification.created"; data: AppNotification };
