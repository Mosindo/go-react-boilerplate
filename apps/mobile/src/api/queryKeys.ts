export const queryKeys = {
  me: ["me"] as const,
  interests: ["interests"] as const,
  discover: ["discover"] as const,
  likes: ["likes"] as const,
  matches: ["matches"] as const,
  match: (id: string) => ["match", id] as const,
  messages: (matchId: string) => ["messages", matchId] as const,
  unreadMessages: ["unread-messages"] as const,
  notifications: ["notifications"] as const,
  unreadNotifications: ["unread-notifications"] as const,
  profile: (id: string) => ["profile", id] as const,
  blocks: ["blocks"] as const
};
