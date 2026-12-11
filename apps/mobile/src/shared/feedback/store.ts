import { useSyncExternalStore } from "react";

type FeedbackState = {
  error: string | null;
};

let state: FeedbackState = { error: null };
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((listener) => listener());
}

/** Shows a global, dismissible error banner (network and server failures). */
export function showGlobalError(message: string) {
  if (!message || state.error === message) {
    return;
  }
  state = { error: message };
  emit();
}

export function clearGlobalError() {
  if (!state.error) {
    return;
  }
  state = { error: null };
  emit();
}

export function useGlobalFeedback(): FeedbackState {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    () => state,
    () => state
  );
}
