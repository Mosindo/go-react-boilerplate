export type Gender = "woman" | "man" | "nonbinary";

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
  id: number;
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

export type Preferences = {
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
  showDistance: boolean;
  discoverable: boolean;
};

export type MissingField = "firstName" | "birthdate" | "gender" | "interestedIn" | "photos" | "location";

export type MyProfile = {
  userId: string;
  firstName: string;
  birthdate: string | null;
  age: number | null;
  gender: Gender | null;
  bio: string;
  jobTitle: string;
  city: string;
  hasLocation: boolean;
  locationUpdatedAt: string | null;
  isComplete: boolean;
  underReview: boolean;
  missing: MissingField[];
  photos: Photo[];
  interests: Interest[];
  preferences: Preferences;
};

export type ProfileUpdate = Partial<{
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  interestIds: number[];
}>;

export type ProfileCard = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  distanceKm: number | null;
  photos: { id: string; url: string; width: number; height: number }[];
  interests: { id: number; label: string; shared: boolean }[];
  isDemo: boolean;
};

export type MessagePreview = {
  body: string;
  senderId: string;
  createdAt: string;
};

export type MatchSummary = {
  matchId: string;
  conversationId: string;
  matchedAt: string;
  user: {
    id: string;
    firstName: string;
    age: number;
    photoUrl: string;
    isDemo: boolean;
  };
  lastMessage: MessagePreview | null;
  unreadCount: number;
};

export type MatchesPage = {
  matches: MatchSummary[];
  nextCursor: string | null;
};

export type SwipeAction = "like" | "pass";

export type SwipeResult = {
  matched: boolean;
  match?: MatchSummary;
};

export type Message = {
  id: string;
  conversationId: string;
  senderId: string;
  body: string;
  clientId: string | null;
  createdAt: string;
};

export type MessagesPage = {
  messages: Message[];
  nextCursor: string | null;
  otherLastReadAt: string | null;
  matchId: string;
  otherUserId: string;
};

export type AppNotification = {
  id: string;
  type: "match" | "message" | "system";
  title: string;
  body: string;
  conversationId: string | null;
  actorId: string | null;
  isRead: boolean;
  readAt: string | null;
  createdAt: string;
};

export type NotificationsPage = {
  notifications: AppNotification[];
  nextCursor: string | null;
  unreadCount: number;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  photoUrl: string;
  blockedAt: string;
};

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";
