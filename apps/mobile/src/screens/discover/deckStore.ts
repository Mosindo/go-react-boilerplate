import { useSyncExternalStore } from "react";
import { ApiError } from "../../api/client";
import { getDiscovery, swipe } from "../../api/matching";
import type { MatchInfo, ProfileCard, SwipeAction } from "../../api/types";

// Discovery deck shared by the Discover tab and the full-profile screen, so a
// decision taken in either place removes the card everywhere.
type DeckState = {
  queue: ProfileCard[];
  loading: boolean;
  exhausted: boolean;
  error: string | null;
};

let state: DeckState = { queue: [], loading: false, exhausted: false, error: null };
const answered = new Set<string>();
const listeners = new Set<() => void>();

function set(next: Partial<DeckState>) {
  state = { ...state, ...next };
  listeners.forEach((l) => l());
}

export function useDeck(): DeckState {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => state,
    () => state
  );
}

export function findCard(userId: string): ProfileCard | undefined {
  return state.queue.find((c) => c.userId === userId);
}

export async function refill(force = false): Promise<void> {
  if (state.loading || (state.exhausted && !force)) return;
  set({ loading: true, error: null, ...(force ? { exhausted: false } : {}) });
  try {
    const cards = await getDiscovery(10);
    const known = new Set(state.queue.map((c) => c.userId));
    const fresh = cards.filter((c) => !known.has(c.userId) && !answered.has(c.userId));
    set({ queue: [...state.queue, ...fresh], loading: false, exhausted: fresh.length === 0 });
  } catch (err) {
    set({ loading: false, error: err instanceof Error ? err.message : "Chargement impossible." });
  }
}

/** Removes the card immediately (optimistic) and records the decision. */
export async function decide(userId: string, action: SwipeAction): Promise<MatchInfo | null> {
  answered.add(userId);
  set({ queue: state.queue.filter((c) => c.userId !== userId) });
  if (state.queue.length <= 3) void refill();
  try {
    const res = await swipe(userId, action);
    return res.matched && res.match ? res.match : null;
  } catch (err) {
    // A 409 means the decision was already recorded (e.g. double tap): ignore.
    if (err instanceof ApiError && err.status === 409) return null;
    throw err;
  }
}

export function resetDeck(): void {
  answered.clear();
  set({ queue: [], loading: false, exhausted: false, error: null });
}
