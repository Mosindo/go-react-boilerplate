export type PushTarget = { screen: "Chat"; conversationId: string } | { screen: "Likes" } | null;

const UUID = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i;

/** Where a tapped push leads. The payload comes from outside the app: anything unexpected just opens it. */
export function pushTarget(data: unknown): PushTarget {
  if (typeof data !== "object" || data === null) return null;
  const { type, conversationId } = data as Record<string, unknown>;
  if (type === "like.received") return { screen: "Likes" };
  if ((type === "match.new" || type === "message.new") && typeof conversationId === "string" && UUID.test(conversationId)) {
    return { screen: "Chat", conversationId };
  }
  return null;
}
