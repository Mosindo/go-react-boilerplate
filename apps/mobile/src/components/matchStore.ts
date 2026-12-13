import { useSyncExternalStore } from "react";
import type { MatchInfo } from "../api/types";

let current: MatchInfo | null = null;
const shown = new Set<string>();
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

/** Shows the match celebration once per match (HTTP response and realtime event may both report it). */
export function showMatch(match: MatchInfo) {
  if (shown.has(match.matchId)) {
    return;
  }
  shown.add(match.matchId);
  current = match;
  emit();
}

export function dismissMatch() {
  current = null;
  emit();
}

export function useCurrentMatch(): MatchInfo | null {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => current,
    () => current
  );
}
