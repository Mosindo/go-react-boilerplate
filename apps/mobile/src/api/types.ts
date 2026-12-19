export type Gender = "woman" | "man" | "nonbinary";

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

export type CardInterest = Interest & { shared: boolean };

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

export type PrivacySettings = {
  discoverable: boolean;
  showDistance: boolean;
};

export type MissingField = "firstName" | "birthdate" | "gender" | "photos";

export type OwnProfile = {
  userId: string;
  firstName: string;
  birthdate: string | null;
  age: number | null;
  gender: Gender | null;
  bio: string;
  jobTitle: string;
  city: string;
  hasLocation: boolean;
  interests: Interest[];
  photos: Photo[];
  preferences: Preferences;
  settings: PrivacySettings;
  complete: boolean;
  missing: MissingField[];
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
  recentlyActive: boolean;
  isDemo: boolean;
  interests: CardInterest[];
  photos: Photo[];
};

export type ProfilePatch = Partial<{
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio: string;
  jobTitle: string;
  city: string;
  interestIds: number[];
}>;

export type SwipeDirection = "like" | "pass";

export type SwipeResult = {
  matched: boolean;
  match?: { id: string; createdAt: string; profile: ProfileCard };
};

export type MatchSummary = {
  id: string;
  peer: { userId: string; firstName: string; age: number; photoUrl: string | null };
  createdAt: string;
  lastMessage: { body: string; senderId: string; createdAt: string } | null;
  unreadCount: number;
};

export type MatchDetail = {
  id: string;
  createdAt: string;
  profile: ProfileCard;
};

export type Message = {
  id: string;
  matchId: string;
  senderId: string;
  body: string;
  createdAt: string;
  read: boolean;
};

export type MessagesPage = {
  messages: Message[];
  hasMore: boolean;
  peerLastReadAt: string | null;
};

export type ReadReceipt = { matchId: string; readerId: string; readAt: string };

export type AppNotification = {
  id: string;
  type: "match" | "message";
  title: string;
  body: string;
  matchId: string | null;
  isRead: boolean;
  createdAt: string;
  readAt: string | null;
};

export type Badges = {
  unreadNotifications: number;
  unreadConversations: number;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  blockedAt: string;
};

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";
