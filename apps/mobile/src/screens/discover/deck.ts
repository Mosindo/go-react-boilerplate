import type { PublicProfile } from "../../api/types";

/** Appends newly fetched profiles, skipping ones already in the deck or already answered. */
export function mergeDeck(deck: PublicProfile[], incoming: PublicProfile[], answered: ReadonlySet<string>): PublicProfile[] {
  const present = new Set(deck.map((p) => p.userId));
  const additions = incoming.filter((p) => !present.has(p.userId) && !answered.has(p.userId));
  return additions.length ? [...deck, ...additions] : deck;
}

/**
 * Ids to send as `exclude` so the server skips profiles the client already
 * holds. The server knows recorded answers by itself: when the list is too
 * long, the oldest answers go first and the cards of the deck are kept.
 */
export function excludeIds(deck: PublicProfile[], answered: ReadonlySet<string>, max = 50): string[] {
  const ids = [...answered, ...deck.map((p) => p.userId)];
  return Array.from(new Set(ids)).slice(-max);
}

export const SWIPE_THRESHOLD = 110;
export const SWIPE_VELOCITY = 0.75;

/** Decides the outcome of a released drag gesture. */
export function swipeDecision(dx: number, vx: number): "like" | "pass" | null {
  if (dx > SWIPE_THRESHOLD || (vx > SWIPE_VELOCITY && dx > 30)) {
    return "like";
  }
  if (dx < -SWIPE_THRESHOLD || (vx < -SWIPE_VELOCITY && dx < -30)) {
    return "pass";
  }
  return null;
}
