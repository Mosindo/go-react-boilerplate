import React, { createContext, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { AppState } from "react-native";
import { useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { API_BASE_URL } from "../api/client";
import { queryKeys } from "../api/queryKeys";
import type { MatchSummary, Message, MessagesPage, ReadReceipt } from "../api/types";
import { useAuth } from "../auth/AuthProvider";

export type RealtimeEvent =
  | { type: "message.created"; data: Message }
  | { type: "conversation.read"; data: ReadReceipt }
  | { type: "match.created"; data: MatchSummary }
  | { type: "match.removed"; data: { matchId?: string; conversationId?: string; userId: string } }
  | { type: "notification.created"; data: unknown };

type Listener = (event: RealtimeEvent) => void;

type RealtimeContextValue = {
  connected: boolean;
  subscribe: (listener: Listener) => () => void;
};

const RealtimeContext = createContext<RealtimeContextValue | null>(null);

function websocketUrl(): string | null {
  if (!API_BASE_URL) {
    return null;
  }
  return `${API_BASE_URL.replace(/^http/, "ws")}/realtime`;
}

/** Inserts a message at the top of the cached first page, without duplicates. */
export function addMessageToCache(
  data: InfiniteData<MessagesPage> | undefined,
  message: Message
): InfiniteData<MessagesPage> | undefined {
  if (!data) {
    return data;
  }
  const exists = data.pages.some((page) => page.messages.some((m) => m.id === message.id));
  if (exists) {
    return data;
  }
  const [first, ...rest] = data.pages;
  return { ...data, pages: [{ ...first, messages: [message, ...first.messages] }, ...rest] };
}

export function RealtimeProvider({ children }: { children: ReactNode }) {
  const { status, user, getAccessToken, refreshAccessToken } = useAuth();
  const queryClient = useQueryClient();
  const [connected, setConnected] = useState(false);
  const listeners = useRef(new Set<Listener>());
  const userId = user?.id;

  useEffect(() => {
    if (status !== "signedIn" || !userId) {
      return;
    }
    const url = websocketUrl();
    if (!url) {
      return;
    }

    let socket: WebSocket | null = null;
    let retry = 0;
    let timer: ReturnType<typeof setTimeout> | null = null;
    let disposed = false;

    const handle = (event: RealtimeEvent) => {
      switch (event.type) {
        case "message.created":
          queryClient.setQueryData<InfiniteData<MessagesPage>>(queryKeys.messages(event.data.conversationId), (data) =>
            addMessageToCache(data, event.data)
          );
          void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
          void queryClient.invalidateQueries({ queryKey: queryKeys.badges });
          break;
        case "conversation.read":
          if (event.data.userId !== userId) {
            queryClient.setQueryData<InfiniteData<MessagesPage>>(
              queryKeys.messages(event.data.conversationId),
              (data) =>
                data ? { ...data, pages: data.pages.map((p) => ({ ...p, peerLastReadAt: event.data.readAt })) } : data
            );
          }
          void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
          void queryClient.invalidateQueries({ queryKey: queryKeys.badges });
          break;
        case "match.created":
          void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
          break;
        case "match.removed":
          if (event.data.conversationId) {
            queryClient.removeQueries({ queryKey: queryKeys.messages(event.data.conversationId) });
          }
          void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
          void queryClient.invalidateQueries({ queryKey: queryKeys.badges });
          break;
        case "notification.created":
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
          void queryClient.invalidateQueries({ queryKey: queryKeys.badges });
          break;
      }
      listeners.current.forEach((listener) => listener(event));
    };

    const scheduleReconnect = () => {
      if (disposed) return;
      const delay = Math.min(30_000, 1000 * 2 ** retry) + Math.random() * 500;
      retry += 1;
      timer = setTimeout(connect, delay);
    };

    function connect() {
      if (disposed) return;
      const token = getAccessToken();
      if (!token) return;
      socket = new WebSocket(url as string);
      socket.onopen = () => {
        socket?.send(JSON.stringify({ type: "auth", token }));
      };
      socket.onmessage = (message) => {
        try {
          const event = JSON.parse(String(message.data)) as RealtimeEvent | { type: "ready" };
          if (event.type === "ready") {
            retry = 0;
            setConnected(true);
            // Resync anything missed while disconnected.
            void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
            void queryClient.invalidateQueries({ queryKey: queryKeys.badges });
            return;
          }
          handle(event as RealtimeEvent);
        } catch {
          // Ignore malformed frames.
        }
      };
      socket.onclose = (event) => {
        setConnected(false);
        socket = null;
        if (disposed) return;
        if (event.code === 4401) {
          // Expired access token: refresh, then reconnect.
          void refreshAccessToken().then((next) => {
            if (next) scheduleReconnect();
          });
          return;
        }
        scheduleReconnect();
      };
      socket.onerror = () => {
        socket?.close();
      };
    }

    connect();

    // Reconnect promptly when the app returns to the foreground.
    const appState = AppState.addEventListener("change", (state) => {
      if (state === "active" && !socket && !disposed) {
        if (timer) clearTimeout(timer);
        retry = 0;
        connect();
      }
    });

    return () => {
      disposed = true;
      appState.remove();
      if (timer) clearTimeout(timer);
      socket?.close();
      setConnected(false);
    };
  }, [status, userId, getAccessToken, refreshAccessToken, queryClient]);

  const value = useMemo<RealtimeContextValue>(
    () => ({
      connected,
      subscribe: (listener) => {
        listeners.current.add(listener);
        return () => {
          listeners.current.delete(listener);
        };
      }
    }),
    [connected]
  );

  return <RealtimeContext.Provider value={value}>{children}</RealtimeContext.Provider>;
}

export function useRealtime(): RealtimeContextValue {
  const ctx = useContext(RealtimeContext);
  if (!ctx) {
    throw new Error("useRealtime must be used inside RealtimeProvider");
  }
  return ctx;
}

/** Subscribes to realtime events for the lifetime of the component. */
export function useRealtimeEvent(listener: Listener) {
  const { subscribe } = useRealtime();
  const ref = useRef(listener);
  ref.current = listener;
  useEffect(() => subscribe((event) => ref.current(event)), [subscribe]);
}
