import { WS_URL } from "../config";
import { getValidAccessToken, refreshTokens } from "./session";
import type { AppNotification, MatchInfo, Message } from "./types";

export type RealtimeEvent =
  | { type: "ready" }
  | { type: "message.new"; data: Message }
  | { type: "conversation.read"; data: { conversationId: string; userId: string; readAt: string } }
  | { type: "like.removed" }
  | { type: "match.new"; data: MatchInfo }
  | { type: "match.removed"; data: { matchId: string } }
  | { type: "notification.new"; data: AppNotification };

type Listener = (event: RealtimeEvent) => void;
type StatusListener = (connected: boolean) => void;

const MAX_BACKOFF_MS = 30_000;

/**
 * WebSocket client with authentication frame, automatic reconnection
 * (exponential backoff) and token refresh when the server closes the socket
 * because the access token expired (close code 4001).
 */
export class RealtimeClient {
  private socket: WebSocket | null = null;
  private listeners = new Set<Listener>();
  private statusListeners = new Set<StatusListener>();
  private retry = 0;
  private timer: ReturnType<typeof setTimeout> | null = null;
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
    if (this.timer) {
      clearTimeout(this.timer);
      this.timer = null;
    }
    this.socket?.close();
    this.socket = null;
    this.setConnected(false);
  }

  /** Forces a reconnection now (e.g. when the app returns to foreground). */
  reconnect(): void {
    if (this.stopped) {
      return;
    }
    if (this.socket && (this.socket.readyState === WebSocket.OPEN || this.socket.readyState === WebSocket.CONNECTING)) {
      return;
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

  private async connect(): Promise<void> {
    const token = await getValidAccessToken();
    if (this.stopped) {
      return;
    }
    if (!token) {
      this.scheduleReconnect();
      return;
    }

    const socket = new WebSocket(WS_URL);
    this.socket = socket;

    socket.onopen = () => {
      socket.send(JSON.stringify({ type: "auth", token }));
    };
    socket.onmessage = (message) => {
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
      this.listeners.forEach((listener) => listener(event));
    };
    socket.onclose = (event) => {
      if (this.socket !== socket) {
        return;
      }
      this.socket = null;
      this.setConnected(false);
      if (this.stopped) {
        return;
      }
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
