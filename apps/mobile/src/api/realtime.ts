import { refreshTokens } from "./client";
import { realtimeUrl } from "./config";
import { currentTokens } from "./session";

export type RealtimeEvent =
  | { type: "message.created"; data: import("./types").Message }
  | { type: "conversation.read"; data: { conversationId: string; readerId: string; readAt: string } }
  | { type: "match.created"; data: import("./types").MatchInfo }
  | { type: "match.removed"; data: { matchId: string } }
  | { type: "notification.created"; data: import("./types").AppNotification };

type Listener = (event: RealtimeEvent) => void;
type StatusListener = (connected: boolean) => void;

const CLOSE_TOKEN_EXPIRED = 4001;
const CLOSE_UNAUTHORIZED = 4401;

/**
 * WebSocket connection with first-frame authentication and exponential
 * backoff. When the server closes because the access token expired, the
 * token is refreshed before reconnecting.
 */
export class RealtimeConnection {
  private socket: WebSocket | null = null;
  private stopped = true;
  private attempts = 0;
  private timer: ReturnType<typeof setTimeout> | null = null;
  private listeners = new Set<Listener>();
  private statusListeners = new Set<StatusListener>();
  private connected = false;

  start() {
    if (!this.stopped) {
      return;
    }
    this.stopped = false;
    this.connect();
  }

  stop() {
    this.stopped = true;
    if (this.timer) {
      clearTimeout(this.timer);
      this.timer = null;
    }
    this.socket?.close(1000, "client stop");
    this.socket = null;
    this.setConnected(false);
  }

  /** Forces an immediate reconnect (e.g. when the app returns to foreground). */
  reconnectNow() {
    if (this.stopped || this.connected) {
      return;
    }
    if (this.timer) {
      clearTimeout(this.timer);
      this.timer = null;
    }
    this.attempts = 0;
    this.connect();
  }

  subscribe(listener: Listener): () => void {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  }

  onStatus(listener: StatusListener): () => void {
    this.statusListeners.add(listener);
    listener(this.connected);
    return () => {
      this.statusListeners.delete(listener);
    };
  }

  private setConnected(value: boolean) {
    if (this.connected !== value) {
      this.connected = value;
      this.statusListeners.forEach((l) => l(value));
    }
  }

  private connect() {
    const token = currentTokens()?.accessToken;
    if (this.stopped || !token) {
      return;
    }
    let socket: WebSocket;
    try {
      socket = new WebSocket(realtimeUrl());
    } catch {
      this.scheduleReconnect(false);
      return;
    }
    this.socket = socket;
    socket.onopen = () => {
      socket.send(JSON.stringify({ type: "auth", token }));
    };
    socket.onmessage = (message) => {
      let parsed: { type?: string } | null = null;
      try {
        parsed = JSON.parse(String(message.data)) as { type?: string };
      } catch {
        return;
      }
      if (parsed?.type === "ready") {
        this.attempts = 0;
        this.setConnected(true);
        return;
      }
      if (parsed?.type) {
        this.listeners.forEach((l) => l(parsed as RealtimeEvent));
      }
    };
    socket.onclose = (event) => {
      if (this.socket !== socket) {
        return;
      }
      this.socket = null;
      this.setConnected(false);
      const authProblem = event.code === CLOSE_TOKEN_EXPIRED || event.code === CLOSE_UNAUTHORIZED;
      this.scheduleReconnect(authProblem);
    };
    socket.onerror = () => {
      // onclose follows and handles the retry.
    };
  }

  private scheduleReconnect(refreshFirst: boolean) {
    if (this.stopped) {
      return;
    }
    const delay = refreshFirst ? 0 : Math.min(30_000, 1000 * 2 ** this.attempts);
    this.attempts += 1;
    this.timer = setTimeout(async () => {
      this.timer = null;
      if (refreshFirst) {
        await refreshTokens();
      }
      this.connect();
    }, delay);
  }
}
