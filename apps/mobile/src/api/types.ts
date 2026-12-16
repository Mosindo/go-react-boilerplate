export type Gender = "woman" | "man" | "nonbinary";
export type RelationshipGoal = "long_term" | "short_term" | "friendship" | "unsure";
export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";

export type Me = {
  id: string;
  email: string;
  createdAt: string;
  hasProfile: boolean;
  photoCount: number;
  profileComplete: boolean;
};

export type AuthResponse = {
  accessToken: string;
  refreshToken: string;
  user: Me;
};

export type Interest = { slug: string; label: string };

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
  discoverable: boolean;
  showDistance: boolean;
};

export type OwnProfile = {
  userId: string;
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  occupation: string;
  relationshipGoal: RelationshipGoal;
  city: string;
  hasLocation: boolean;
  interests: Interest[];
  photos: Photo[];
  preferences: Preferences;
  privacy: Privacy;
  complete: boolean;
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  occupation: string;
  relationshipGoal: RelationshipGoal;
  interests: string[];
  interestedIn: Gender[];
};

export type ProfileCard = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  occupation: string;
  relationshipGoal: RelationshipGoal;
  city: string;
  distanceKm: number | null;
  interests: Interest[];
  sharedInterests: string[];
  photos: Photo[];
};

export type MessagePreview = {
  id: string;
  body: string;
  senderId: string;
  createdAt: string;
  readAt: string | null;
};

export type MatchSummary = {
  id: string;
  createdAt: string;
  lastActivityAt: string;
  partner: {
    userId: string;
    firstName: string;
    age: number;
    photo: Photo | null;
  };
  lastMessage: MessagePreview | null;
  unreadCount: number;
};

export type SwipeAction = "like" | "pass";

export type SwipeResult = {
  action: SwipeAction;
  alreadySwiped: boolean;
  matched: boolean;
  match?: MatchSummary;
};

export type Message = {
  id: string;
  matchId: string;
  senderId: string;
  recipientId: string;
  body: string;
  createdAt: string;
  readAt: string | null;
  clientId?: string;
  /** Client-only: optimistic message waiting for the server. */
  pending?: boolean;
  failed?: boolean;
};

export type MessagesPage = {
  messages: Message[];
  hasMore: boolean;
};

export type ReadReceipt = {
  matchId: string;
  readerId: string;
  readAt: string;
  count: number;
};

export type AppNotification = {
  id: string;
  type: "match" | "message";
  title: string;
  body: string;
  data: { matchId?: string };
  isRead: boolean;
  createdAt: string;
  readAt: string | null;
};

export type NotificationsPage = {
  notifications: AppNotification[];
  unreadCount: number;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  blockedAt: string;
};

export type RealtimeEvent =
  | { type: "ready" }
  | { type: "message.created"; data?: Message }
  | { type: "messages.read"; data?: ReadReceipt }
  | { type: "match.created"; data?: MatchSummary }
  | { type: "match.removed"; data?: { matchId?: string; userId?: string } }
  | { type: "notification.created"; data?: AppNotification };
