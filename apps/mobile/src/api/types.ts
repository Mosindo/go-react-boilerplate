export type Gender = "woman" | "man" | "nonbinary";
export type RelationshipGoal = "long_term" | "short_term" | "friendship" | "undecided";
export type SwipeAction = "like" | "pass";
export type ReportReason =
  | "fake_profile"
  | "inappropriate_content"
  | "harassment"
  | "spam"
  | "underage"
  | "other";

export type Interest = { id: number; slug: string; label: string };

export type Photo = { id: string; url: string; position: number; width: number; height: number };

export type OwnProfile = {
  userId: string;
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  city: string;
  jobTitle: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal | null;
  interests: Interest[];
  photos: Photo[];
  hasLocation: boolean;
  isVisible: boolean;
  isComplete: boolean;
  updatedAt: string;
};

export type PublicProfile = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  city: string;
  jobTitle: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal | null;
  interests: Interest[];
  photos: Photo[];
  distanceKm: number | null;
  likedYou: boolean;
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio?: string;
  city?: string;
  jobTitle?: string;
  heightCm?: number | null;
  relationshipGoal?: RelationshipGoal | null;
  interestIds?: number[];
};

export type Preferences = {
  interestedIn: Gender[];
  minAge: number;
  maxAge: number;
  maxDistanceKm: number;
};

export type UserSummary = { userId: string; firstName: string; age: number; photoUrl: string | null };

export type Message = {
  id: string;
  conversationId: string;
  senderId: string;
  body: string;
  createdAt: string;
};

export type ConversationSummary = {
  id: string;
  matchId: string;
  matchedAt: string;
  user: UserSummary;
  lastMessage: Message | null;
  unreadCount: number;
};

export type NotificationType = "match" | "like" | "message";

export type AppNotification = {
  id: string;
  type: NotificationType;
  title: string;
  body: string;
  data: Record<string, string>;
  isRead: boolean;
  createdAt: string;
};

export type Me = {
  id: string;
  email: string;
  createdAt: string;
  hasProfile: boolean;
  photoCount: number;
  profileComplete: boolean;
};

export type AuthResponse = { accessToken: string; refreshToken: string; user: Me };

export type Badges = { unreadMessages: number; unreadNotifications: number; likesReceived: number };

export type BlockedUser = { userId: string; firstName: string; blockedAt: string };

export type Page<T> = { items: T[]; nextCursor: string | null };

export type SwipeResult = { matched: boolean; conversation: ConversationSummary | null };

export type MessagesPage = {
  messages: Message[];
  otherLastReadAt: string | null;
  nextCursor: string | null;
};

export type NotificationsPage = {
  notifications: AppNotification[];
  unreadCount: number;
  nextCursor: string | null;
};
