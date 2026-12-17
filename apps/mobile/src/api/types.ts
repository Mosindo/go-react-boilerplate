// Types mirror the Go API responses (services/api/internal/features/*/model.go).

export type Gender = "woman" | "man" | "nonbinary";
export type RelationshipGoal = "long_term" | "short_term" | "friendship" | "unsure";
export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";
export type SwipeAction = "like" | "pass";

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
  slug: string;
  label: string;
  category: string;
};

export type Photo = {
  id: string;
  url: string;
  width: number;
  height: number;
  position: number;
};

export type OwnProfile = {
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal;
  city: string;
  hasLocation: boolean;
  discoverable: boolean;
  showDistance: boolean;
  interests: Interest[];
};

export type Preferences = {
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
};

export type Completion = {
  hasProfile: boolean;
  hasPhoto: boolean;
  hasLocation: boolean;
  hasPreferences: boolean;
  isComplete: boolean;
};

export type Me = {
  profile: OwnProfile | null;
  preferences: Preferences | null;
  photos: Photo[];
  completion: Completion;
  isDemo: boolean;
};

export type PublicProfile = {
  id: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal;
  city: string;
  distanceKm: number | null;
  photos: Photo[];
  interests: Interest[];
  isDemo: boolean;
};

export type ProfileSummary = {
  id: string;
  firstName: string;
  age: number;
  photo: Photo | null;
  isDemo: boolean;
  city: string;
};

export type MatchInfo = {
  id: string;
  conversationId: string;
  user: ProfileSummary;
};

export type SwipeResult = {
  matched: boolean;
  match: MatchInfo | null;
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
  user: ProfileSummary;
  lastMessage: MessagePreview | null;
  unreadCount: number;
  otherLastReadAt: string | null;
  createdAt: string;
  activityAt: string;
};

export type ConversationsPage = {
  conversations: Conversation[];
  unreadConversations: number;
  nextCursor: string | null;
};

export type Message = {
  id: string;
  conversationId: string;
  senderId: string;
  body: string;
  createdAt: string;
  clientId?: string;
  /** Client-only delivery state for optimistic messages. */
  status?: "sending" | "failed";
};

export type MessagesPage = {
  messages: Message[];
  otherLastReadAt: string | null;
  nextCursor: string | null;
};

export type NotificationType = "match" | "message" | "like";

export type AppNotification = {
  id: string;
  type: NotificationType;
  title: string;
  body: string;
  data: Record<string, string>;
  isRead: boolean;
  createdAt: string;
  readAt: string | null;
};

export type NotificationsPage = {
  notifications: AppNotification[];
  unreadCount: number;
  nextCursor: string | null;
};

export type BlockedUser = {
  user: ProfileSummary;
  blockedAt: string;
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal;
  city: string;
  interests: string[];
};

export type RealtimeEvent =
  | { type: "ready"; data: Record<string, never> }
  | { type: "message.new"; data: Message }
  | { type: "conversation.read"; data: { conversationId: string; userId: string; readAt: string } }
  | { type: "match.new"; data: MatchInfo }
  | { type: "match.removed"; data: { matchId: string; conversationId: string } }
  | { type: "notification.new"; data: AppNotification };
