export const queryKeys = {
  me: ["me"] as const,
  myProfile: ["my-profile"] as const,
  interests: ["interests"] as const,
  discovery: ["discovery"] as const,
  matches: ["matches"] as const,
  match: (id: string) => ["matches", id] as const,
  messages: (conversationId: string) => ["messages", conversationId] as const,
  profile: (userId: string) => ["profile", userId] as const,
  notifications: ["notifications"] as const,
  blocks: ["blocks"] as const
};
