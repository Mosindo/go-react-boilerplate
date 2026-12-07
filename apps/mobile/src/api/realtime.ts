import { WS_URL } from "../config";
import { getTokens, refreshAccessToken } from "./session";
import type { Message } from "./types";

export type RealtimeEvent =
  | { type: "ready" }
  | { type: "message"; conversationId: string; message: Message }
  | { type: "read"; conversationId: string; userId: string; lastReadAt: string }
  | { type: "match"; matchId: string; conversationId: string; userId: string }
  | { type: "unmatch"; matchId: string; conversationId: string }
  | { type: "notification"; kind: string };

export type RealtimeStatus = "connecting" | "online" | "offline";

const MAX_BACKOFF_MS = 30_000;

/**
 * Keeps a WebSocket open while the app is signed in. The access token is sent
 * in the first frame (never in the URL). When the server closes with 4401
 * (expired token) the client refreshes the session and reconnects; other
 * disconnections retry with exponential backoff.
 */
export function connectRealtime(onEvent: (e: RealtimeEvent) => void, onStatus: (s: RealtimeStatus) => void): () => void {
  let socket: WebSocket | null = null;
  let stopped = false;
  let attempt = 0;
  let timer: ReturnType<typeof setTimeout> | null = null;

  const schedule = (delay: number) => {
    if (stopped) return;
    timer = setTimeout(open, delay);
  };

  function open() {
    const token = getTokens()?.accessToken;
    if (stopped || !token) {
      onStatus("offline");
      return;
    }
    onStatus("connecting");
    const ws = new WebSocket(WS_URL);
    socket = ws;

    ws.onopen = () => {
      ws.send(JSON.stringify({ type: "auth", token }));
    };
    ws.onmessage = (msg) => {
      try {
        const event = JSON.parse(String(msg.data)) as RealtimeEvent;
        if (event.type === "ready") {
          attempt = 0;
          onStatus("online");
        }
        onEvent(event);
      } catch {
        // Ignore malformed frames.
      }
    };
    ws.onclose = (ev) => {
      socket = null;
      if (stopped) return;
      onStatus("offline");
      if (ev.code === 4401) {
        void refreshAccessToken().then((fresh) => {
          if (fresh) schedule(200);
        });
        return;
      }
      attempt += 1;
      schedule(Math.min(MAX_BACKOFF_MS, 1000 * 2 ** Math.min(attempt, 5)));
    };
    ws.onerror = () => {
      ws.close();
    };
  }

  open();

  return () => {
    stopped = true;
    if (timer) clearTimeout(timer);
    socket?.close();
    socket = null;
  };
}
