import { useQueryClient, type InfiniteData } from "@tanstack/react-query";
import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { AppState } from "react-native";
import { API_BASE_URL } from "../api/client";
import { realtimeApi } from "../api/lueur";
import type { Message, MessagesPage } from "../api/types";
import { showToast } from "../ui";
import { isRecentLocalMatch } from "./localMatches";
import { keys } from "./queryClient";
import { addMessageToCache } from "./queries";

type RealtimeEvent =
  | { type: "ready" }
  | { type: "message.created"; data: Message }
  | { type: "conversation.read"; data: { conversationId: string; userId: string; readAt: string } }
  | { type: "match.created"; data: { matchId: string; conversationId: string; userId: string } }
  | { type: "match.ended"; data: { matchId: string; conversationId: string } }
  | { type: "notification.created"; data: { id: string; type: string } };

type Listener = (event: RealtimeEvent) => void;

type RealtimeContextValue = { connected: boolean; subscribe: (listener: Listener) => () => void };

const RealtimeContext = createContext<RealtimeContextValue>({ connected: false, subscribe: () => () => undefined });

/**
 * Keeps one WebSocket open while the member is signed in and onboarded. Events patch or
 * invalidate React Query caches so every screen stays in sync without polling. On any
 * disconnect it reconnects with exponential backoff and refetches to catch up.
 */
export function RealtimeProvider({ enabled, userId, children }: { enabled: boolean; userId: string | null; children: ReactNode }) {
  const qc = useQueryClient();
  const [connected, setConnected] = useState(false);
  const listeners = useRef(new Set<Listener>());
  const subscribe = useCallback((listener: Listener) => {
    listeners.current.add(listener);
    return () => {
      listeners.current.delete(listener);
    };
  }, []);

  useEffect(() => {
    if (!enabled || !userId) return;
    let socket: WebSocket | null = null;
    let stopped = false;
    let attempt = 0;
    let retryTimer: ReturnType<typeof setTimeout> | undefined;

    const handle = (event: RealtimeEvent) => {
      switch (event.type) {
        case "message.created": {
          const msg = event.data;
          qc.setQueryData<InfiniteData<MessagesPage, string | undefined>>(keys.messages(msg.conversationId), (data) => addMessageToCache(data, msg));
          void qc.invalidateQueries({ queryKey: keys.conversations });
          if (msg.senderUserId !== userId) void qc.invalidateQueries({ queryKey: keys.badges });
          break;
        }
        case "conversation.read":
          qc.setQueryData<InfiniteData<MessagesPage, string | undefined>>(keys.messages(event.data.conversationId), (data) =>
            data ? { ...data, pages: data.pages.map((p, i) => (i === 0 ? { ...p, peerLastReadAt: event.data.readAt } : p)) } : data
          );
          void qc.invalidateQueries({ queryKey: keys.conversations });
          break;
        case "match.created":
          void qc.invalidateQueries({ queryKey: keys.conversations });
          void qc.invalidateQueries({ queryKey: keys.likes });
          void qc.invalidateQueries({ queryKey: keys.badges });
          if (!isRecentLocalMatch(event.data.conversationId)) showToast("Nouveau match ! Ouvrez vos messages.", "success");
          break;
        case "match.ended":
          void qc.invalidateQueries({ queryKey: keys.conversations });
          qc.removeQueries({ queryKey: keys.messages(event.data.conversationId) });
          break;
        case "notification.created":
          void qc.invalidateQueries({ queryKey: keys.notifications });
          void qc.invalidateQueries({ queryKey: keys.badges });
          break;
        default:
          break;
      }
      listeners.current.forEach((l) => l(event));
    };

    const connect = async () => {
      if (stopped) return;
      if (socket && (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING)) return;
      try {
        const { ticket } = await realtimeApi.ticket();
        if (stopped) return;
        const url = `${API_BASE_URL.replace(/^http/, "ws")}/realtime/ws?ticket=${encodeURIComponent(ticket)}`;
        const ws = new WebSocket(url);
        socket = ws;
        ws.onmessage = (e) => {
          try {
            const event = JSON.parse(String(e.data)) as RealtimeEvent;
            if (event.type === "ready") {
              attempt = 0;
              setConnected(true);
              // Catch up on anything missed while disconnected.
              void qc.invalidateQueries({ queryKey: keys.conversations });
              void qc.invalidateQueries({ queryKey: keys.badges });
            }
            handle(event);
          } catch {
            // Ignore malformed frames.
          }
        };
        ws.onclose = () => {
          setConnected(false);
          scheduleReconnect();
        };
        ws.onerror = () => ws.close();
      } catch {
        scheduleReconnect();
      }
    };

    const scheduleReconnect = () => {
      if (stopped) return;
      if (retryTimer) clearTimeout(retryTimer);
      const delay = Math.min(30_000, 1000 * 2 ** attempt);
      attempt += 1;
      retryTimer = setTimeout(() => void connect(), delay);
    };

    void connect();
    const sub = AppState.addEventListener("change", (state) => {
      if (state === "active" && (!socket || socket.readyState === WebSocket.CLOSED)) {
        if (retryTimer) clearTimeout(retryTimer);
        attempt = 0;
        void connect();
      }
    });

    return () => {
      stopped = true;
      sub.remove();
      if (retryTimer) clearTimeout(retryTimer);
      socket?.close();
      setConnected(false);
    };
  }, [enabled, userId, qc]);

  const value = useMemo(() => ({ connected, subscribe }), [connected, subscribe]);
  return <RealtimeContext.Provider value={value}>{children}</RealtimeContext.Provider>;
}

export function useRealtime(): RealtimeContextValue {
  return useContext(RealtimeContext);
}
