import type { AppNotification, Match, Message } from "../api/types";

export type RealtimeEvent =
  | { type: "ready" }
  | { type: "message.new"; data: Message }
  | { type: "conversation.read"; data: { conversationId: string; userId: string; readAt: string } }
  | { type: "match.new"; data: Match }
  | { type: "match.removed"; data: { matchId: string } }
  | { type: "notification.new"; data: AppNotification };

type Handler = (event: RealtimeEvent) => void;
const handlers = new Set<Handler>();

export function onRealtimeEvent(handler: Handler): () => void {
  handlers.add(handler);
  return () => handlers.delete(handler);
}

export function emitRealtimeEvent(event: RealtimeEvent) {
  handlers.forEach((handler) => handler(event));
}

/** Matches already celebrated in the UI (avoids a toast after the match modal). */
export const announcedMatches = new Set<string>();
