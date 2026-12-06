export type Gender = "woman" | "man" | "nonbinary";
export type LookingFor = "serious" | "casual" | "friends" | "unsure";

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

export type PhotoRef = {
  id: string;
  url: string;
  position: number;
};

export type Photo = PhotoRef & {
  width: number;
  height: number;
};

export type MyProfile = {
  userId: string;
  firstName: string;
  birthDate: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  lookingFor: LookingFor;
  hasLocation: boolean;
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
  isVisible: boolean;
  interests: Interest[];
  photos: PhotoRef[];
};

export type MyProfileResponse = {
  profile: MyProfile | null;
  isComplete: boolean;
};

export type ProfileInput = {
  firstName: string;
  birthDate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  lookingFor: LookingFor;
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
  interests: string[];
};

/** Public card of another member: no exact location, no birth date. */
export type ProfileCard = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  lookingFor: LookingFor;
  distanceKm: number | null;
  interests: Interest[];
  photos: PhotoRef[];
  isDemo: boolean;
};

export type Match = {
  id: string;
  conversationId: string;
  createdAt: string;
  profile: ProfileCard;
};

export type SwipeResult = {
  matched: boolean;
  match?: Match;
};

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
  profile: ProfileCard;
  lastMessage: Message | null;
  unreadCount: number;
  otherLastReadAt: string | null;
};

export type ConversationsPage = {
  conversations: Conversation[];
  hasMore: boolean;
};

export type MessagesPage = {
  messages: Message[];
  hasMore: boolean;
  otherLastReadAt: string | null;
};

export type ReadEvent = {
  conversationId: string;
  userId: string;
  readAt: string;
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
