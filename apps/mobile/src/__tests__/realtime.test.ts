import { RealtimeClient } from "../api/realtime";
import * as session from "../api/session";

class FakeSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSED = 3;
  static all: FakeSocket[] = [];
  readyState = FakeSocket.CONNECTING;
  sent: string[] = [];
  onopen?: () => void;
  onmessage?: (message: { data: string }) => void;
  onclose?: (event: { code: number }) => void;

  constructor() {
    FakeSocket.all.push(this);
  }
  send(data: string) {
    this.sent.push(data);
  }
  /** Like a dead network: no close event follows. */
  close() {
    this.readyState = FakeSocket.CLOSED;
  }
  receive(event: object) {
    this.onmessage?.({ data: JSON.stringify(event) });
  }
  accept() {
    this.readyState = FakeSocket.OPEN;
    this.onopen?.();
    this.receive({ type: "ready" });
  }
}

const settle = () => jest.advanceTimersByTimeAsync(0);
const pings = (socket: FakeSocket) => socket.sent.filter((frame) => frame.includes("ping")).length;

describe("RealtimeClient", () => {
  const realWebSocket = globalThis.WebSocket;
  let client: RealtimeClient;

  beforeEach(async () => {
    jest.useFakeTimers();
    FakeSocket.all = [];
    globalThis.WebSocket = FakeSocket as unknown as typeof WebSocket;
    jest.spyOn(session, "getValidAccessToken").mockResolvedValue("token");
    client = new RealtimeClient();
  });
  afterEach(() => {
    client.stop();
    globalThis.WebSocket = realWebSocket;
    jest.restoreAllMocks();
    jest.useRealTimers();
  });

  it("stays connected while the server answers pings", async () => {
    client.start();
    await settle();
    const [socket] = FakeSocket.all;
    socket.accept();
    for (let i = 1; i <= 3; i++) {
      await jest.advanceTimersByTimeAsync(25_000);
      expect(pings(socket)).toBe(i);
      socket.receive({ type: "pong" });
    }
    expect(client.isConnected()).toBe(true);
    expect(FakeSocket.all).toHaveLength(1);
  });

  it("replaces a connection that died without a close event", async () => {
    client.start();
    await settle();
    const [dead] = FakeSocket.all;
    dead.accept();
    await jest.advanceTimersByTimeAsync(35_000);
    expect(client.isConnected()).toBe(false);
    await jest.advanceTimersByTimeAsync(2_000);
    expect(FakeSocket.all).toHaveLength(2);
    FakeSocket.all[1].accept();
    expect(client.isConnected()).toBe(true);

    const listener = jest.fn();
    client.subscribe(listener);
    dead.receive({ type: "like.removed" });
    dead.onclose?.({ code: 1006 });
    expect(listener).not.toHaveBeenCalled();
    expect(client.isConnected()).toBe(true);
  });

  it("gives up on a connection attempt that never completes", async () => {
    client.start();
    await settle();
    await jest.advanceTimersByTimeAsync(17_000);
    expect(FakeSocket.all).toHaveLength(2);
  });

  it("opens a single connection when asked to reconnect while connecting", async () => {
    client.start();
    client.reconnect();
    await settle();
    client.reconnect();
    await settle();
    expect(FakeSocket.all).toHaveLength(1);
  });

  it("checks the connection when the app returns to foreground", async () => {
    client.start();
    await settle();
    const [socket] = FakeSocket.all;
    socket.accept();
    client.reconnect();
    expect(pings(socket)).toBe(1);
  });

  it("does not connect once stopped", async () => {
    client.start();
    client.stop();
    await settle();
    expect(FakeSocket.all).toHaveLength(0);
  });
});
