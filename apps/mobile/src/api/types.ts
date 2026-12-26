export type Gender = "woman" | "man" | "nonbinary";
export type RelationshipGoal = "serious" | "casual" | "friendship" | "unsure";
export type SwipeAction = "like" | "pass";
export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "scam" | "underage" | "other";

export type Me = {
  id: string;
  email: string;
  createdAt: string;
  hasProfile: boolean;
  profileComplete: boolean;
};

export type AuthResponse = {
  accessToken: string;
  refreshToken: string;
  user: Me;
};

export type Interest = {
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

export type Preferences = {
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
};

export type OwnProfile = {
  userId: string;
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  relationshipGoal: RelationshipGoal;
  city: string;
  hasLocation: boolean;
  isVisible: boolean;
  /** Set by moderation: hidden from discovery until a moderator lifts it. */
  underReview: boolean;
  showDistance: boolean;
  interests: Interest[];
  photos: Photo[];
  preferences: Preferences;
  complete: boolean;
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  relationshipGoal: RelationshipGoal;
  city: string;
};

export type PublicProfile = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  relationshipGoal: RelationshipGoal;
  city: string;
  distanceKm: number | null;
  interests: Interest[];
  sharedInterests: string[];
  photos: Photo[];
  isDemo: boolean;
  matchId: string | null;
};

export type LikedProfile = PublicProfile & { likedAt: string };

export type MatchInfo = {
  matchId: string;
  conversationId: string;
  profile: PublicProfile;
};

export type SwipeResponse = {
  matched: boolean;
  match: MatchInfo | null;
};

export type Message = {
  id: string;
  conversationId: string;
  senderId: string;
  body: string;
  createdAt: string;
  /** Client-only: message not yet acknowledged by the server. */
  pending?: boolean;
};

export type Conversation = {
  id: string;
  matchId: string;
  matchedAt: string;
  peer: {
    userId: string;
    firstName: string;
    photoUrl: string | null;
    isDemo: boolean;
  };
  lastMessage: Message | null;
  unreadCount: number;
  peerLastReadAt: string | null;
  lastActivityAt: string;
};

export type Page<T> = {
  items: T[];
  nextCursor: string | null;
};

export type MessagesPage = {
  messages: Message[];
  nextCursor: string | null;
  peerLastReadAt: string | null;
};

export type AppNotification = {
  id: string;
  type: "match.new" | "like.received";
  title: string;
  body: string;
  data: Record<string, string>;
  isRead: boolean;
  createdAt: string;
  readAt: string | null;
};

export type EndedMatch = {
  matchId: string;
  userId: string;
  firstName: string;
  matchedAt: string;
  endedAt: string;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  photoUrl: string | null;
  blockedAt: string;
};
