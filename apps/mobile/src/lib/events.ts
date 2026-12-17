// Tiny typed event bus for cross-screen signals that must not travel through
// navigation params (functions are not serializable).
import type { MatchInfo, SwipeAction } from "../api/types";

type Events = {
  swiped: { userId: string; action: SwipeAction; match: MatchInfo | null };
};

type Handler<K extends keyof Events> = (payload: Events[K]) => void;
type AnyHandler = (payload: never) => void;
const handlers = new Map<keyof Events, Set<AnyHandler>>();

export function on<K extends keyof Events>(event: K, handler: Handler<K>): () => void {
  let set = handlers.get(event);
  if (!set) {
    set = new Set();
    handlers.set(event, set);
  }
  set.add(handler as AnyHandler);
  return () => {
    set.delete(handler as AnyHandler);
  };
}

export function emit<K extends keyof Events>(event: K, payload: Events[K]): void {
  handlers.get(event)?.forEach((h) => (h as Handler<K>)(payload));
}

/** Matches already celebrated locally (so realtime does not toast them twice). */
export const celebratedMatches = new Set<string>();

/**
 * Users we are currently liking. The server pushes "match.new" before the
 * HTTP swipe response arrives, so realtime must not toast those matches:
 * the swipe response shows the full celebration instead.
 */
export const pendingLikes = new Set<string>();
