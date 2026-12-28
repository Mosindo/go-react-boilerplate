import { WS_URL } from "../config";
import { getValidAccessToken, refreshTokens } from "./session";
import type { AppNotification, MatchInfo, Message } from "./types";

export type RealtimeEvent =
  | { type: "ready" }
  | { type: "pong" }
  | { type: "message.new"; data: Message }
  | { type: "conversation.read"; data: { conversationId: string; userId: string; readAt: string } }
  | { type: "like.removed" }
  | { type: "match.new"; data: MatchInfo }
  | { type: "match.removed"; data: { matchId: string } }
  | { type: "notification.new"; data: AppNotification };

type Listener = (event: RealtimeEvent) => void;
type StatusListener = (connected: boolean) => void;

const MAX_BACKOFF_MS = 30_000;
/** Silence after which the client checks that the connection still works. */
const PING_AFTER_MS = 25_000;
/** Time allowed for the server to answer a ping. */
const PONG_TIMEOUT_MS = 10_000;
/** Time allowed to connect and authenticate. */
const CONNECT_TIMEOUT_MS = 15_000;

/**
 * WebSocket client with authentication frame, automatic reconnection
 * (exponential backoff) and token refresh when the server closes the socket
 * because the access token expired (close code 4001). Pings detect connections
 * that died without a close event, as when a phone changes network.
 */
export class RealtimeClient {
  private socket: WebSocket | null = null;
  private listeners = new Set<Listener>();
  private statusListeners = new Set<StatusListener>();
  private retry = 0;
  private timer: ReturnType<typeof setTimeout> | null = null;
  private watchdog: ReturnType<typeof setTimeout> | null = null;
  /** Identifies the latest connection attempt; older ones give up. */
  private attempt = 0;
  private stopped = true;
  private connected = false;

  start(): void {
    if (!this.stopped || !WS_URL) {
      return;
    }
    this.stopped = false;
    void this.connect();
  }

  stop(): void {
    this.stopped = true;
    this.attempt += 1;
    if (this.timer) {
      clearTimeout(this.timer);
      this.timer = null;
    }
    this.dropSocket();
  }

  /** Checks the connection now, or reconnects (e.g. when the app returns to foreground). */
  reconnect(): void {
    if (this.stopped) {
      return;
    }
    if (this.socket) {
      if (this.connected) {
        this.ping();
      }
      return; // Otherwise still connecting, under the watchdog.
    }
    if (this.timer) {
      clearTimeout(this.timer);
      this.timer = null;
    }
    this.retry = 0;
    void this.connect();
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

  isConnected(): boolean {
    return this.connected;
  }

  private setConnected(value: boolean) {
    if (this.connected !== value) {
      this.connected = value;
      this.statusListeners.forEach((listener) => listener(value));
    }
  }

  /** Abandons the current socket without waiting for its close event, which a dead network delays. */
  private dropSocket(): void {
    this.watch(null);
    const socket = this.socket;
    this.socket = null;
    socket?.close();
    this.setConnected(false);
  }

  private watch(next: { after: number; run: () => void } | null): void {
    if (this.watchdog) {
      clearTimeout(this.watchdog);
    }
    this.watchdog = next ? setTimeout(next.run, next.after) : null;
  }

  private readonly giveUp = (): void => {
    this.dropSocket();
    this.scheduleReconnect();
  };

  private readonly ping = (): void => {
    if (this.socket?.readyState !== WebSocket.OPEN) {
      this.giveUp();
      return;
    }
    this.socket.send(JSON.stringify({ type: "ping" }));
    this.watch({ after: PONG_TIMEOUT_MS, run: this.giveUp });
  };

  private async connect(): Promise<void> {
    if (this.socket) {
      return;
    }
    const attempt = ++this.attempt;
    const token = await getValidAccessToken();
    if (attempt !== this.attempt) {
      return;
    }
    if (!token) {
      this.scheduleReconnect();
      return;
    }

    const socket = new WebSocket(WS_URL);
    this.socket = socket;
    this.watch({ after: CONNECT_TIMEOUT_MS, run: this.giveUp });

    socket.onopen = () => {
      socket.send(JSON.stringify({ type: "auth", token }));
    };
    socket.onmessage = (message) => {
      if (this.socket !== socket) {
        return;
      }
      let event: RealtimeEvent;
      try {
        event = JSON.parse(String(message.data)) as RealtimeEvent;
      } catch {
        return;
      }
      if (event.type === "ready") {
        this.retry = 0;
        this.setConnected(true);
      }
      if (this.connected) {
        this.watch({ after: PING_AFTER_MS, run: this.ping });
      }
      if (event.type === "pong") {
        return;
      }
      this.listeners.forEach((listener) => listener(event));
    };
    socket.onclose = (event) => {
      if (this.socket !== socket) {
        return;
      }
      this.dropSocket();
      if (event.code === 4001) {
        void refreshTokens().finally(() => this.scheduleReconnect(0));
        return;
      }
      this.scheduleReconnect();
    };
    socket.onerror = () => {
      // onclose follows and handles the reconnection.
    };
  }

  private scheduleReconnect(delay?: number): void {
    if (this.stopped || this.timer) {
      return;
    }
    const wait = delay ?? Math.min(MAX_BACKOFF_MS, 1000 * 2 ** this.retry) + Math.random() * 500;
    this.retry += 1;
    this.timer = setTimeout(() => {
      this.timer = null;
      void this.connect();
    }, wait);
  }
}

export const realtime = new RealtimeClient();
