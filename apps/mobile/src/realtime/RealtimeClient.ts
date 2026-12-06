import { API_BASE_URL } from "../config";

export type RealtimeEvent = { type: string; data?: unknown };
type Listener = (event: RealtimeEvent) => void;

type Options = {
  getToken: () => string | null;
  refreshToken: () => Promise<string | null>;
  onStatus?: (connected: boolean) => void;
};

const MAX_BACKOFF_MS = 30_000;

/**
 * WebSocket client with automatic reconnection. The access token is sent in the
 * first frame (never in the URL, where it could end up in logs).
 */
export class RealtimeClient {
  private socket: WebSocket | null = null;
  private listeners = new Set<Listener>();
  private attempts = 0;
  private timer: ReturnType<typeof setTimeout> | null = null;
  private stopped = true;

  constructor(private readonly options: Options) {}

  static url(): string {
    return API_BASE_URL.replace(/^http/, "ws") + "/ws";
  }

  start(): void {
    if (!this.stopped || !API_BASE_URL) {
      return;
    }
    this.stopped = false;
    this.connect();
  }

  stop(): void {
    this.stopped = true;
    if (this.timer) {
      clearTimeout(this.timer);
      this.timer = null;
    }
    this.socket?.close();
    this.socket = null;
    this.options.onStatus?.(false);
  }

  /** Reconnect now (e.g. app returned to the foreground). */
  poke(): void {
    if (this.stopped) {
      return;
    }
    if (!this.socket || this.socket.readyState === WebSocket.CLOSED) {
      if (this.timer) {
        clearTimeout(this.timer);
        this.timer = null;
      }
      this.connect();
    }
  }

  subscribe(listener: Listener): () => void {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  }

  private connect(): void {
    const token = this.options.getToken();
    if (!token) {
      this.schedule();
      return;
    }
    const socket = new WebSocket(RealtimeClient.url());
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
        this.attempts = 0;
        this.options.onStatus?.(true);
      }
      this.listeners.forEach((listener) => listener(event));
    };
    socket.onclose = (closeEvent) => {
      if (this.socket !== socket) {
        return;
      }
      this.socket = null;
      this.options.onStatus?.(false);
      if (this.stopped) {
        return;
      }
      if (closeEvent.code === 4401) {
        // Access token expired: renew it before reconnecting.
        void this.options.refreshToken().then(() => this.schedule());
        return;
      }
      this.schedule();
    };
    socket.onerror = () => {
      socket.close();
    };
  }

  private schedule(): void {
    if (this.stopped || this.timer) {
      return;
    }
    const delay = Math.min(MAX_BACKOFF_MS, 1000 * 2 ** this.attempts) * (0.75 + Math.random() * 0.5);
    this.attempts += 1;
    this.timer = setTimeout(() => {
      this.timer = null;
      if (!this.stopped) {
        this.connect();
      }
    }, delay);
  }
}
