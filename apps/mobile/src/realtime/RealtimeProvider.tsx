import React, { createContext, useContext, useEffect, useRef, useState } from "react";
import { AppState } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { realtimeApi } from "../api/social";
import type { Message, ReadReceipt } from "../api/types";
import { websocketUrl } from "../config";
import { applyReadReceipt, insertMessage, keys, type MessagesCache } from "../hooks/queries";
import { useSession } from "../session/SessionProvider";

type RealtimeEvent =
  | { type: "message.new"; data: Message }
  | { type: "message.read"; data: ReadReceipt }
  | { type: "match.new"; data: { matchId: string } }
  | { type: "match.ended"; data: { matchId: string } }
  | { type: "notification.new"; data: unknown };

const RealtimeContext = createContext<{ connected: boolean }>({ connected: false });

/**
 * Keeps a WebSocket open while signed in and folds server events into the
 * React Query cache. Reconnects with exponential backoff; screens fall back
 * to polling while disconnected.
 */
export function RealtimeProvider({ children }: { children: React.ReactNode }) {
  const { status, user } = useSession();
  const client = useQueryClient();
  const [connected, setConnected] = useState(false);
  const selfId = user?.id;
  const socketRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    if (status !== "signedIn" || !selfId) {
      return;
    }
    let stopped = false;
    let retry = 0;
    let timer: ReturnType<typeof setTimeout> | null = null;

    const handle = (event: RealtimeEvent) => {
      switch (event.type) {
        case "message.new": {
          const matchId = event.data.matchId;
          client.setQueryData<MessagesCache>(keys.messages(matchId), (c) => insertMessage(c, event.data));
          void client.invalidateQueries({ queryKey: keys.matches });
          void client.invalidateQueries({ queryKey: keys.badges });
          break;
        }
        case "message.read":
          client.setQueryData<MessagesCache>(keys.messages(event.data.matchId), (c) =>
            applyReadReceipt(c, selfId, event.data.readAt)
          );
          break;
        case "match.new":
          void client.invalidateQueries({ queryKey: keys.matches });
          void client.invalidateQueries({ queryKey: keys.discovery });
          break;
        case "match.ended":
          void client.invalidateQueries({ queryKey: keys.matches });
          void client.invalidateQueries({ queryKey: keys.match(event.data.matchId) });
          void client.invalidateQueries({ queryKey: keys.messages(event.data.matchId) });
          void client.invalidateQueries({ queryKey: keys.badges });
          break;
        case "notification.new":
          void client.invalidateQueries({ queryKey: keys.notifications });
          void client.invalidateQueries({ queryKey: keys.badges });
          break;
      }
    };

    const schedule = () => {
      if (stopped) return;
      const delay = Math.min(30_000, 1000 * 2 ** retry);
      retry += 1;
      timer = setTimeout(connect, delay);
    };

    async function connect() {
      if (stopped) return;
      try {
        const { ticket } = await realtimeApi.ticket();
        if (stopped) return;
        const socket = new WebSocket(websocketUrl(`/realtime?ticket=${encodeURIComponent(ticket)}`));
        socketRef.current = socket;
        socket.onopen = () => {
          retry = 0;
          setConnected(true);
          // Catch up on anything missed while offline.
          void client.invalidateQueries({ queryKey: keys.matches });
          void client.invalidateQueries({ queryKey: keys.badges });
        };
        socket.onmessage = (msg) => {
          try {
            handle(JSON.parse(String(msg.data)) as RealtimeEvent);
          } catch {
            // Ignore malformed frames.
          }
        };
        socket.onclose = () => {
          setConnected(false);
          if (socketRef.current === socket) {
            socketRef.current = null;
          }
          schedule();
        };
        socket.onerror = () => socket.close();
      } catch {
        schedule();
      }
    }

    void connect();

    const sub = AppState.addEventListener("change", (state) => {
      if (state === "active" && !socketRef.current && !stopped) {
        if (timer) clearTimeout(timer);
        retry = 0;
        void connect();
      }
    });

    return () => {
      stopped = true;
      if (timer) clearTimeout(timer);
      sub.remove();
      socketRef.current?.close();
      socketRef.current = null;
      setConnected(false);
    };
  }, [client, selfId, status]);

  return <RealtimeContext.Provider value={{ connected }}>{children}</RealtimeContext.Provider>;
}

export function useRealtime() {
  return useContext(RealtimeContext);
}
