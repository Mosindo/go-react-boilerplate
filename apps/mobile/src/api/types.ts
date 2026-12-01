export type Gender = "woman" | "man" | "nonbinary";
export type RelationshipGoal = "long_term" | "short_term" | "friendship" | "unsure";
export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";

export type AuthUser = {
  id: string;
  email: string;
  createdAt: string;
};

export type AuthResponse = {
  accessToken: string;
  refreshToken: string;
  user: AuthUser;
};

export type Interest = {
  slug: string;
  label: string;
};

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
  occupation: string;
  relationshipGoal: RelationshipGoal;
  city: string;
  distanceKm?: number;
  photos: Photo[];
  interests: Interest[];
};

export type OwnProfile = {
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  occupation: string;
  relationshipGoal: RelationshipGoal;
  city: string;
  hasLocation: boolean;
  photos: Photo[];
  interests: Interest[];
};

export type Preferences = {
  interestedIn: Gender[];
  minAge: number;
  maxAge: number;
  maxDistanceKm: number;
  discoverable: boolean;
  showDistance: boolean;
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
  occupation: string;
  relationshipGoal: RelationshipGoal;
  city: string;
  interests: string[];
};

export type LastMessage = {
  id: string;
  senderUserId: string;
  content: string;
  createdAt: string;
};

export type MatchSummary = {
  id: string;
  conversationId: string;
  createdAt: string;
  user: ProfileCard;
  lastMessage?: LastMessage;
  unreadCount: number;
};

export type SwipeResult = {
  matched: boolean;
  match?: MatchSummary;
};

export type Message = {
  id: string;
  conversationId: string;
  senderUserId: string;
  content: string;
  createdAt: string;
};

export type MessagesPage = {
  messages: Message[];
  hasMore: boolean;
  otherLastReadAt?: string;
};

export type AppNotification = {
  id: string;
  type: string;
  title: string;
  body: string;
  data: Record<string, string>;
  isRead: boolean;
  createdAt: string;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  blockedAt: string;
};
