export const queryKeys = {
  me: ["me"] as const,
  myProfile: ["me", "profile"] as const,
  interests: ["interests"] as const,
  discovery: ["discovery"] as const,
  publicProfile: (userId: string) => ["profiles", userId] as const,
  matches: ["matches"] as const,
  match: (matchId: string) => ["matches", matchId] as const,
  messages: (matchId: string) => ["messages", matchId] as const,
  notifications: ["notifications"] as const,
  blocks: ["blocks"] as const
};
