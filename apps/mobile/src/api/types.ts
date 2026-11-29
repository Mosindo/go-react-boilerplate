export type Gender = "woman" | "man" | "nonbinary";
export type RelationshipGoal = "long_term" | "short_term" | "friendship" | "unsure";
export type Decision = "like" | "pass";

export type Photo = {
  id: string;
  url: string;
  position: number;
  width: number;
  height: number;
};

export type Interest = {
  id: number;
  slug: string;
  label: string;
  category: string;
};

export type ProfileCard = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  education: string;
  city: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal | null;
  interests: Interest[];
  sharedInterests: number;
  photos: Photo[];
  distanceKm: number | null;
  isDemo: boolean;
};

export type MyProfile = {
  firstName: string;
  birthdate: string;
  age: number;
  gender: Gender;
  bio: string;
  jobTitle: string;
  education: string;
  city: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal | null;
  interests: Interest[];
  hasLocation: boolean;
  locationUpdatedAt: string | null;
  discoverable: boolean;
  showDistance: boolean;
};

export type Preferences = {
  interestedIn: Gender[];
  ageMin: number;
  ageMax: number;
  maxDistanceKm: number;
};

export type Completion = {
  hasProfile: boolean;
  hasPreferences: boolean;
  hasPhoto: boolean;
  hasLocation: boolean;
  isComplete: boolean;
};

export type MyProfileState = {
  profile: MyProfile | null;
  preferences: Preferences | null;
  photos: Photo[];
  completion: Completion;
};

export type ProfileInput = {
  firstName: string;
  birthdate: string;
  gender: Gender;
  bio?: string;
  jobTitle?: string;
  education?: string;
  city?: string;
  heightCm?: number | null;
  relationshipGoal?: RelationshipGoal | null;
  interestIds?: number[];
};

export type Readiness = {
  ready: boolean;
  hasProfile: boolean;
  hasPreferences: boolean;
  hasPhoto: boolean;
  hasLocation: boolean;
};

export type DiscoverResponse = {
  profiles: ProfileCard[];
  readiness: Readiness;
};

export type Peer = {
  userId: string;
  firstName: string;
  age: number;
  photo: Photo | null;
};

export type LastMessage = {
  content: string;
  senderId: string;
  createdAt: string;
};

export type Match = {
  id: string;
  conversationId: string;
  createdAt: string;
  peer: Peer;
  lastMessage: LastMessage | null;
  unreadCount: number;
  peerLastReadAt: string | null;
};

export type DecideResponse = {
  action: Decision;
  alreadyDecided: boolean;
  matched: boolean;
  match?: Match;
};

export type ProfileViewResponse = {
  profile: ProfileCard;
  matchId: string | null;
  likedMe: boolean;
  myDecision: Decision | null;
};

export type Message = {
  id: string;
  conversationId: string;
  senderId: string;
  content: string;
  createdAt: string;
};

export type MessagesPage = {
  messages: Message[];
  hasMore: boolean;
  peerLastReadAt: string | null;
};

export type ReadEvent = {
  conversationId: string;
  readerId: string;
  readAt: string;
};

export type AppNotification = {
  id: string;
  type: "match.created" | "like.received" | string;
  title: string;
  body: string;
  data: Record<string, string>;
  isRead: boolean;
  createdAt: string;
  readAt?: string;
};

export type NotificationsResponse = {
  notifications: AppNotification[];
  unreadCount: number;
};

export type BlockedUser = {
  userId: string;
  firstName: string;
  photo: Photo | null;
  blockedAt: string;
};

export type ReportReason = "fake_profile" | "inappropriate_content" | "harassment" | "spam" | "underage" | "other";
