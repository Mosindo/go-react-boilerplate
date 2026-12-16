import { useSyncExternalStore } from "react";

/**
 * Keeps the onboarding flow on screen until the person finishes it, even
 * though the profile becomes "complete" as soon as the first photo exists.
 */
let active = false;
const listeners = new Set<() => void>();

export function setOnboardingActive(value: boolean) {
  if (active !== value) {
    active = value;
    listeners.forEach((l) => l());
  }
}

export function useOnboardingActive(): boolean {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => active,
    () => active
  );
}
