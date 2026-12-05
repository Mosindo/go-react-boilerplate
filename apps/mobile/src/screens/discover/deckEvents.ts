import type { SwipeAction } from "../../api/types";

/** Lets the profile detail screen drive the discovery deck (like/pass/remove). */
export type DeckDecision = { userId: string; action: SwipeAction | "remove" };
type Listener = (decision: DeckDecision) => void;
const listeners = new Set<Listener>();

export function onDeckDecision(listener: Listener): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function emitDeckDecision(decision: DeckDecision) {
  listeners.forEach((l) => l(decision));
}

/** Filters changed: the deck must drop its queue and fetch again. */
const resetListeners = new Set<() => void>();

export function onDeckReset(listener: () => void): () => void {
  resetListeners.add(listener);
  return () => resetListeners.delete(listener);
}

export function resetDeck() {
  resetListeners.forEach((l) => l());
}
