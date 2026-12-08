import { useSyncExternalStore } from "react";

// Profiles the user acted on during this session (like/pass/block/report).
// The server already excludes them from new candidate pages; this store hides
// them instantly from data that was fetched earlier.
let handled: ReadonlySet<string> = new Set();
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

export function markHandled(userId: string): void {
  if (!handled.has(userId)) {
    handled = new Set([...handled, userId]);
    emit();
  }
}

export function resetHandled(): void {
  handled = new Set();
  emit();
}

export function useHandledProfiles(): ReadonlySet<string> {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => handled
  );
}
