import React, { createContext, useContext, useEffect, useMemo, useRef, useState } from "react";
import { AppState } from "react-native";
import { useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { websocketUrl } from "../api/client";
import { realtimeApi } from "../api/endpoints";
import { queryKeys } from "../api/queries";
import type { Message, MessagesPage } from "../api/types";

export type RealtimeEvent =
  | { type: "message.created"; data: Message }
  | { type: "match.read"; data: { matchId: string; userId: string; readAt: string } }
  | { type: "match.created"; data: { matchId: string; userId: string; firstName: string } }
  | { type: "match.removed"; data: { matchId: string } }
  | { type: "notification.created"; data: unknown };

type Listener = (event: RealtimeEvent) => void;

type RealtimeValue = {
  connected: boolean;
  subscribe: (listener: Listener) => () => void;
};

const RealtimeContext = createContext<RealtimeValue>({ connected: false, subscribe: () => () => undefined });

type MessagesCache = InfiniteData<MessagesPage, string | undefined>;

/**
 * Keeps one WebSocket open while signed in and folds server events into the
 * React Query cache. On every (re)connection the relevant queries are
 * invalidated, so a missed event is never lost: REST stays the source of truth.
 */
export function RealtimeProvider({ enabled, children }: { enabled: boolean; children: React.ReactNode }) {
  const queryClient = useQueryClient();
  const listeners = useRef(new Set<Listener>());
  const [connected, setConnected] = useState(false);

  useEffect(() => {
    if (!enabled) {
      return;
    }
    let socket: WebSocket | null = null;
    let retryTimer: ReturnType<typeof setTimeout> | null = null;
    let attempts = 0;
    let disposed = false;

    const handle = (event: RealtimeEvent) => {
      switch (event.type) {
        case "message.created": {
          const msg = event.data;
          queryClient.setQueryData<MessagesCache>(queryKeys.messages(msg.matchId), (cache) => {
            if (!cache || cache.pages.length === 0) {
              return cache;
            }
            const [first, ...rest] = cache.pages;
            if (cache.pages.some((p) => p.messages.some((m) => m.id === msg.id))) {
              return cache;
            }
            return { ...cache, pages: [{ ...first, messages: [msg, ...first.messages] }, ...rest] };
          });
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          break;
        }
        case "match.read":
          queryClient.setQueryData<MessagesCache>(queryKeys.messages(event.data.matchId), (cache) =>
            cache ? { ...cache, pages: cache.pages.map((p) => ({ ...p, otherLastReadAt: event.data.readAt })) } : cache
          );
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          break;
        case "match.created":
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          break;
        case "match.removed":
          queryClient.removeQueries({ queryKey: queryKeys.messages(event.data.matchId) });
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          break;
        case "notification.created":
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
          break;
      }
      listeners.current.forEach((l) => l(event));
    };

    const scheduleReconnect = () => {
      if (disposed || retryTimer) return;
      const delay = Math.min(30_000, 1000 * 2 ** attempts) + Math.random() * 500;
      attempts += 1;
      retryTimer = setTimeout(() => {
        retryTimer = null;
        void connect();
      }, delay);
    };

    const connect = async () => {
      if (disposed || socket) return;
      try {
        const { ticket } = await realtimeApi.ticket();
        if (disposed) return;
        const ws = new WebSocket(websocketUrl(`/realtime?ticket=${encodeURIComponent(ticket)}`));
        socket = ws;
        ws.onopen = () => {
          attempts = 0;
          setConnected(true);
          // Resync anything we may have missed while disconnected.
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
          void queryClient.invalidateQueries({ queryKey: ["messages"] });
        };
        ws.onmessage = (e) => {
          try {
            handle(JSON.parse(String(e.data)) as RealtimeEvent);
          } catch {
            // Ignore malformed frames.
          }
        };
        ws.onclose = () => {
          socket = null;
          setConnected(false);
          scheduleReconnect();
        };
        ws.onerror = () => ws.close();
      } catch {
        scheduleReconnect();
      }
    };

    void connect();
    const appStateSub = AppState.addEventListener("change", (state) => {
      if (state === "active" && !socket) {
        attempts = 0;
        if (retryTimer) {
          clearTimeout(retryTimer);
          retryTimer = null;
        }
        void connect();
      }
    });

    return () => {
      disposed = true;
      appStateSub.remove();
      if (retryTimer) clearTimeout(retryTimer);
      socket?.close();
      socket = null;
      setConnected(false);
    };
  }, [enabled, queryClient]);

  const value = useMemo<RealtimeValue>(
    () => ({
      connected,
      subscribe: (listener) => {
        listeners.current.add(listener);
        return () => listeners.current.delete(listener);
      }
    }),
    [connected]
  );

  return <RealtimeContext.Provider value={value}>{children}</RealtimeContext.Provider>;
}

export function useRealtime(): RealtimeValue {
  return useContext(RealtimeContext);
}
