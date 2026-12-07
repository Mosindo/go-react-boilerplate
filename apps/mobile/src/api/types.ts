export type Gender = "woman" | "man" | "nonbinary";
export type RelationshipGoal = "long_term" | "short_term" | "friendship" | "unsure";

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
  shared?: boolean;
};

export type Photo = {
  id: string;
  url: string;
  position: number;
  width?: number;
  height?: number;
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
  relationshipGoal: RelationshipGoal;
  hasLocation: boolean;
  isVisible: boolean;
  hideDistance: boolean;
  isComplete: boolean;
  photos: Photo[];
  interests: Interest[];
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  relationshipGoal: RelationshipGoal;
  interestIds: number[];
};

export type ProfileCard = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  relationshipGoal: RelationshipGoal;
  distanceKm: number | null;
  photos: Photo[];
  interests: Interest[];
};

export type Preferences = {
  interestedIn: Gender[];
  minAge: number;
  maxAge: number;
  maxDistanceKm: number;
  notifyMatches: boolean;
  notifyMessages: boolean;
};

export type SwipeAction = "like" | "pass";

export type SwipeResult = {
  matched: boolean;
  match?: {
    id: string;
    conversationId: string;
    createdAt: string;
    profile?: ProfileCard;
  };
};

export type Message = {
  id: string;
  conversationId: string;
  senderUserId: string;
  content: string;
  createdAt: string;
};

export type Conversation = {
  id: string;
  matchId: string;
  matchedAt: string;
  peer: { userId: string; firstName: string; photoUrl: string | null };
  lastMessage: Message | null;
  unreadCount: number;
};

export type MessagePage = {
  messages: Message[];
  hasMore: boolean;
  peerLastReadAt: string | null;
};

export type AppNotification = {
  id: string;
  type: "match" | "message" | string;
  title: string;
  body: string;
  data: Record<string, string>;
  isRead: boolean;
  createdAt: string;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  photoUrl: string | null;
  blockedAt: string;
};

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";
