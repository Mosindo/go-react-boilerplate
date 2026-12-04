export const queryKeys = {
  me: ["me"] as const,
  myProfile: ["my-profile"] as const,
  interests: ["interests"] as const,
  discovery: ["discovery"] as const,
  profile: (userId: string) => ["profile", userId] as const,
  conversations: ["conversations"] as const,
  conversation: (id: string) => ["conversation", id] as const,
  messages: (id: string) => ["messages", id] as const,
  notifications: ["notifications"] as const,
  badges: ["badges"] as const,
  blocks: ["blocks"] as const
};
