import { refreshAccessToken } from "./client";
import { API_BASE_URL, websocketUrl } from "./config";
import { getTokens } from "./session";
import type { AppNotification, ConversationSummary, Message } from "./types";

export type RealtimeEvent =
  | { type: "message.created"; data: Message }
  | { type: "conversation.read"; data: { conversationId: string; userId: string; readAt: string } }
  | { type: "conversation.removed"; data: { conversationId: string } }
  | { type: "match.created"; data: ConversationSummary }
  | { type: "notification.created"; data: AppNotification };

type Handlers = {
  onEvent: (event: RealtimeEvent) => void;
  /** Called after every successful (re)connection so callers can refetch what they may have missed. */
  onReady: () => void;
};

const AUTH_FAILED_CLOSE_CODE = 4401;
const MAX_BACKOFF_MS = 30_000;

function isRealtimeEvent(value: unknown): value is RealtimeEvent {
  if (!value || typeof value !== "object") {
    return false;
  }
  const candidate = value as { type?: unknown; data?: unknown };
  return typeof candidate.type === "string" && typeof candidate.data === "object" && candidate.data !== null;
}

/** Small WebSocket client with token auth, exponential backoff and automatic token refresh. */
export class RealtimeConnection {
  private socket: WebSocket | null = null;
  private attempts = 0;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private stopped = false;

  constructor(private readonly handlers: Handlers) {}

  start() {
    this.stopped = false;
    this.connect();
  }

  stop() {
    this.stopped = true;
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    const socket = this.socket;
    this.socket = null;
    socket?.close(1000, "client closed");
  }

  /** Forces a fresh connection, e.g. when the app returns to the foreground. */
  reconnectNow() {
    if (this.stopped) {
      return;
    }
    if (this.socket && this.socket.readyState === WebSocket.OPEN) {
      return;
    }
    this.attempts = 0;
    this.scheduleReconnect(0);
  }

  private connect() {
    const token = getTokens()?.accessToken;
    if (this.stopped || !token || !API_BASE_URL) {
      return;
    }

    const socket = new WebSocket(websocketUrl());
    this.socket = socket;

    socket.onopen = () => {
      socket.send(JSON.stringify({ type: "auth", token }));
    };

    socket.onmessage = (message) => {
      let payload: unknown;
      try {
        payload = JSON.parse(String(message.data));
      } catch {
        return;
      }
      if (payload && typeof payload === "object" && (payload as { type?: unknown }).type === "ready") {
        this.attempts = 0;
        this.handlers.onReady();
        return;
      }
      if (isRealtimeEvent(payload)) {
        this.handlers.onEvent(payload);
      }
    };

    socket.onclose = (event) => {
      if (this.socket !== socket) {
        return;
      }
      this.socket = null;
      if (this.stopped) {
        return;
      }
      if (event.code === AUTH_FAILED_CLOSE_CODE) {
        void refreshAccessToken().then((nextToken) => {
          if (nextToken) {
            this.scheduleReconnect(0);
          }
        });
        return;
      }
      this.scheduleReconnect();
    };

    socket.onerror = () => {
      // onclose follows and handles the reconnection.
    };
  }

  private scheduleReconnect(delayOverride?: number) {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
    }
    const base = Math.min(MAX_BACKOFF_MS, 1000 * 2 ** this.attempts);
    const delay = delayOverride ?? base / 2 + Math.random() * (base / 2);
    this.attempts += 1;
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      const stale = this.socket;
      this.socket = null;
      stale?.close();
      this.connect();
    }, delay);
  }
}
