import { AppState, type AppStateStatus } from "react-native";
import { refreshTokens } from "../api/client";
import { websocketUrl } from "../api/config";
import { getTokens } from "../store/tokenStore";

export type RealtimeEvent = { type: string; data?: unknown };
type Listener = (event: RealtimeEvent) => void;

const HEARTBEAT_MS = 20_000;
const MAX_BACKOFF_MS = 30_000;
const UNAUTHORIZED_CLOSE = 4401;

/**
 * WebSocket client with authentication handshake, heartbeat, exponential backoff and
 * foreground/background awareness. Events are fanned out to subscribers.
 */
class RealtimeClient {
  private socket: WebSocket | null = null;
  private listeners = new Set<Listener>();
  private attempts = 0;
  private running = false;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private heartbeatTimer: ReturnType<typeof setInterval> | null = null;
  private appStateSub: { remove: () => void } | null = null;

  start() {
    if (this.running) {
      return;
    }
    this.running = true;
    this.appStateSub = AppState.addEventListener("change", this.onAppStateChange);
    this.connect();
  }

  stop() {
    this.running = false;
    this.appStateSub?.remove();
    this.appStateSub = null;
    this.teardown();
  }

  subscribe(listener: Listener): () => void {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  }

  private onAppStateChange = (state: AppStateStatus) => {
    if (!this.running) {
      return;
    }
    if (state === "active") {
      if (!this.socket) {
        this.attempts = 0;
        this.connect();
      }
    } else if (state === "background") {
      this.teardown();
    }
  };

  private connect() {
    const token = getTokens()?.accessToken;
    if (!this.running || !token || this.socket) {
      return;
    }
    let socket: WebSocket;
    try {
      socket = new WebSocket(websocketUrl());
    } catch {
      this.scheduleReconnect();
      return;
    }
    this.socket = socket;

    socket.onopen = () => {
      socket.send(JSON.stringify({ type: "auth", token }));
      this.heartbeatTimer = setInterval(() => {
        if (socket.readyState === WebSocket.OPEN) {
          socket.send(JSON.stringify({ type: "ping" }));
        }
      }, HEARTBEAT_MS);
    };

    socket.onmessage = (message) => {
      let event: RealtimeEvent;
      try {
        event = JSON.parse(String(message.data)) as RealtimeEvent;
      } catch {
        return;
      }
      if (event.type === "ready") {
        this.attempts = 0;
      }
      if (event.type !== "pong") {
        this.listeners.forEach((listener) => listener(event));
      }
    };

    socket.onclose = (event) => {
      this.clearTimers();
      this.socket = null;
      if (!this.running) {
        return;
      }
      if (event.code === UNAUTHORIZED_CLOSE) {
        // The access token expired: refresh it, then reconnect.
        void refreshTokens().then((tokens) => {
          if (tokens) {
            this.scheduleReconnect();
          }
        });
        return;
      }
      this.scheduleReconnect();
    };

    socket.onerror = () => {
      socket.close();
    };
  }

  private scheduleReconnect() {
    if (!this.running || this.reconnectTimer) {
      return;
    }
    const delay = Math.min(MAX_BACKOFF_MS, 1000 * 2 ** this.attempts);
    this.attempts += 1;
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      this.connect();
    }, delay);
  }

  private clearTimers() {
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer);
      this.heartbeatTimer = null;
    }
  }

  private teardown() {
    this.clearTimers();
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    const socket = this.socket;
    this.socket = null;
    socket?.close();
  }
}

export const realtime = new RealtimeClient();
