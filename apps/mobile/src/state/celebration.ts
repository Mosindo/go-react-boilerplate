import { useSyncExternalStore } from "react";
import type { Match } from "../api/types";

// Holds the match to celebrate ("C'est réciproque !"). A match is celebrated
// at most once, whether it arrives from the like response or the WebSocket.
let current: Match | null = null;
const seen = new Set<string>();
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

export function celebrateMatch(match: Match) {
  if (seen.has(match.id)) return;
  seen.add(match.id);
  current = match;
  emit();
}

export function dismissCelebration() {
  current = null;
  emit();
}

export function useCelebration(): Match | null {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => current,
    () => current
  );
}
