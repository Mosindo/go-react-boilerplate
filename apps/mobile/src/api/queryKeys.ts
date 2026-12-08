export const queryKeys = {
  me: ["me"] as const,
  profile: ["profile", "mine"] as const,
  interests: ["interests"] as const,
  candidates: ["discovery", "candidates"] as const,
  card: (userId: string) => ["profile", "card", userId] as const,
  matches: ["matches"] as const,
  match: (matchId: string) => ["matches", "detail", matchId] as const,
  messages: (matchId: string) => ["messages", matchId] as const,
  notifications: ["notifications"] as const,
  unreadCount: ["notifications", "unread"] as const,
  blocks: ["blocks"] as const
};
