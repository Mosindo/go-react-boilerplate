import type { PushTarget } from "./target";
import type { PushStatus } from "./types";

// Browsers rely on the in-app notifications and the realtime connection.

export type { PushStatus } from "./types";

export async function pushStatus(): Promise<PushStatus> {
  return "unsupported";
}

export async function registerPush(_options?: { ask?: boolean }): Promise<PushStatus> {
  return "unsupported";
}

export function onPushOpened(_open: (target: NonNullable<PushTarget>) => void): () => void {
  return () => undefined;
}
