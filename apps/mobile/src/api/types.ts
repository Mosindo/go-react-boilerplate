// Types mirroring the Go API responses.

export type Gender = "woman" | "man" | "nonbinary";
export type RelationshipGoal = "long_term" | "short_term" | "friendship" | "undecided";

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

export type MyProfile = {
  userId: string;
  firstName: string;
  birthdate: string | null;
  age: number | null;
  gender: Gender | null;
  bio: string;
  jobTitle: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal | null;
  city: string;
  hasLocation: boolean;
  isVisible: boolean;
  showDistance: boolean;
  interests: Interest[];
  photos: Photo[];
  preferences: Preferences;
  isComplete: boolean;
  missing: string[];
};

export type ProfileUpdate = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal | null;
  city: string;
};

export type ProfileCard = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal | null;
  city: string;
  distanceKm: number | null;
  interests: Interest[];
  sharedInterestIds: number[];
  photos: Photo[];
};

export type UserSummary = {
  userId: string;
  firstName: string;
  age: number | null;
  photoUrl: string | null;
};

export type MatchInfo = {
  id: string;
  createdAt: string;
  user: UserSummary;
};

export type SwipeAction = "like" | "pass";

export type SwipeResult = {
  matched: boolean;
  match: MatchInfo | null;
};

export type Message = {
  id: string;
  matchId: string;
  senderId: string;
  body: string;
  createdAt: string;
};

export type MatchSummary = {
  id: string;
  createdAt: string;
  user: UserSummary;
  lastMessage: Message | null;
  unreadCount: number;
};

export type MatchesPage = {
  matches: MatchSummary[];
  nextCursor: string | null;
};

export type MessagesPage = {
  messages: Message[];
  otherLastReadAt: string | null;
  nextCursor: string | null;
};

export type AppNotification = {
  id: string;
  type: "match" | "message";
  title: string;
  body: string;
  data: { matchId?: string; userId?: string };
  isRead: boolean;
  createdAt: string;
  readAt: string | null;
};

export type NotificationsPage = {
  notifications: AppNotification[];
  nextCursor: string | null;
};

export type BlockedUser = {
  user: UserSummary;
  blockedAt: string;
};

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";
