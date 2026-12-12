import { useSyncExternalStore } from "react";

type Listener = () => void;

let connected = false;
let activeConversationId: string | null = null;
const listeners = new Set<Listener>();

function emit() {
  listeners.forEach((listener) => listener());
}

function subscribe(listener: Listener) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function setRealtimeConnected(value: boolean) {
  if (connected !== value) {
    connected = value;
    emit();
  }
}

/** True while the WebSocket is open; screens use it to disable fallback polling. */
export function useRealtimeConnected(): boolean {
  return useSyncExternalStore(subscribe, () => connected, () => connected);
}

export function setActiveConversation(matchId: string | null) {
  activeConversationId = matchId;
}

export function getActiveConversation(): string | null {
  return activeConversationId;
}
