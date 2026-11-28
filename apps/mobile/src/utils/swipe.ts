// Gesture decision logic for the discovery card, kept pure for unit tests.

export type SwipeDecision = "like" | "pass" | null;

export const SWIPE_DISTANCE_RATIO = 0.28;
export const SWIPE_VELOCITY = 0.9;

/**
 * Decides whether a released drag commits a swipe. A swipe commits when the
 * card travelled far enough or was flicked fast enough in the same direction.
 */
export function decideSwipe(dx: number, vx: number, cardWidth: number): SwipeDecision {
  const threshold = cardWidth * SWIPE_DISTANCE_RATIO;
  if (dx > threshold || (vx > SWIPE_VELOCITY && dx > 24)) return "like";
  if (dx < -threshold || (vx < -SWIPE_VELOCITY && dx < -24)) return "pass";
  return null;
}

/** Card rotation in degrees for a horizontal offset (capped). */
export function rotationFor(dx: number, cardWidth: number): number {
  const max = 12;
  const value = (dx / Math.max(cardWidth, 1)) * max * 1.6;
  return Math.max(-max, Math.min(max, value));
}

/** 0..1 opacity of the LIKE / PASS stamp while dragging. */
export function stampOpacity(dx: number, cardWidth: number, direction: "like" | "pass"): number {
  const signed = direction === "like" ? dx : -dx;
  return Math.max(0, Math.min(1, signed / (cardWidth * SWIPE_DISTANCE_RATIO)));
}

/** Removes duplicates while keeping order (deck refills may overlap). */
export function mergeDeck<T extends { userId: string }>(deck: T[], incoming: T[], seen: Set<string>): T[] {
  const ids = new Set(deck.map((c) => c.userId));
  const next = [...deck];
  for (const card of incoming) {
    if (!ids.has(card.userId) && !seen.has(card.userId)) {
      ids.add(card.userId);
      next.push(card);
    }
  }
  return next;
}
