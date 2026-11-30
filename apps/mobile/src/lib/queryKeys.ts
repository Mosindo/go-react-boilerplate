export const queryKeys = {
  me: ["me"] as const,
  profile: ["profile"] as const,
  interests: ["interests"] as const,
  discover: ["discover"] as const,
  likes: ["likes"] as const,
  conversations: ["conversations"] as const,
  conversation: (matchId: string) => ["conversation", matchId] as const,
  messages: (matchId: string) => ["messages", matchId] as const,
  publicProfile: (userId: string) => ["public-profile", userId] as const,
  notifications: ["notifications"] as const,
  unread: ["notifications", "unread"] as const,
  blocks: ["blocks"] as const
};
