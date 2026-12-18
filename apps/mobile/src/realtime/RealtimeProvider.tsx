import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import { AppState } from "react-native";
import type { InfiniteData } from "@tanstack/react-query";
import { createRealtimeUrl } from "../api/realtime";
import type { ConversationsResponse, MatchInfo, MessagesResponse, RealtimeEvent } from "../api/types";
import { queryClient, queryKeys } from "../hooks/queryClient";
import { showToast } from "../shared/feedback";

type RealtimeContextValue = {
  connected: boolean;
  pendingMatch: MatchInfo | null;
  showMatch: (match: MatchInfo) => void;
  dismissMatch: () => void;
  setActiveChat: (userId: string | null) => void;
};

const RealtimeContext = createContext<RealtimeContextValue | null>(null);

type MessagesCache = InfiniteData<MessagesResponse, string | undefined>;

function appendMessage(userId: string, event: Extract<RealtimeEvent, { type: "message.created" }>) {
  queryClient.setQueryData<MessagesCache>(queryKeys.messages(userId), (cache) => {
    if (!cache || cache.pages.length === 0) return cache;
    const [first, ...rest] = cache.pages;
    if (first.messages.some((m) => m.id === event.data.message.id)) return cache;
    return { ...cache, pages: [{ ...first, messages: [...first.messages, event.data.message] }, ...rest] };
  });
}

function updateReadReceipt(userId: string, readAt: string) {
  queryClient.setQueryData<MessagesCache>(queryKeys.messages(userId), (cache) => {
    if (!cache || cache.pages.length === 0) return cache;
    const [first, ...rest] = cache.pages;
    return { ...cache, pages: [{ ...first, otherLastReadAt: readAt }, ...rest] };
  });
}

function nameFor(userId: string): string | null {
  const chats = queryClient.getQueryData<ConversationsResponse>(queryKeys.chats);
  return chats?.chats.find((c) => c.user.userId === userId)?.user.firstName ?? null;
}

export function RealtimeProvider({ enabled, children }: { enabled: boolean; children: React.ReactNode }) {
  const [connected, setConnected] = useState(false);
  const [pendingMatch, setPendingMatch] = useState<MatchInfo | null>(null);
  const shownMatches = useRef(new Set<string>());
  const activeChat = useRef<string | null>(null);

  const showMatch = useCallback((match: MatchInfo) => {
    if (shownMatches.current.has(match.id)) return;
    shownMatches.current.add(match.id);
    setPendingMatch(match);
  }, []);

  const handleEvent = useCallback(
    (event: RealtimeEvent) => {
      switch (event.type) {
        case "message.created": {
          const { userId, message } = event.data;
          appendMessage(userId, event);
          if (message.senderUserId === userId) {
            // Replying implies having read everything before (server-side rule).
            updateReadReceipt(userId, message.createdAt);
          }
          void queryClient.invalidateQueries({ queryKey: queryKeys.chats });
          if (message.senderUserId === userId && activeChat.current !== userId) {
            const name = nameFor(userId);
            showToast(name ? `Nouveau message de ${name}` : "Nouveau message", "info");
          }
          break;
        }
        case "message.read":
          updateReadReceipt(event.data.userId, event.data.readAt);
          break;
        case "match.created":
          void queryClient.invalidateQueries({ queryKey: queryKeys.chats });
          showMatch(event.data);
          break;
        case "match.ended":
          void queryClient.invalidateQueries({ queryKey: queryKeys.chats });
          queryClient.removeQueries({ queryKey: queryKeys.messages(event.data.userId) });
          break;
        case "notification.created":
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
          break;
        default:
          break;
      }
    },
    [showMatch]
  );

  useEffect(() => {
    if (!enabled) {
      setConnected(false);
      return;
    }
    let socket: WebSocket | null = null;
    let retryTimer: ReturnType<typeof setTimeout> | null = null;
    let attempt = 0;
    let stopped = false;

    const scheduleReconnect = () => {
      if (stopped) return;
      const delay = Math.min(30_000, 1000 * 2 ** attempt) + Math.random() * 500;
      attempt += 1;
      retryTimer = setTimeout(connect, delay);
    };

    async function connect() {
      if (stopped) return;
      try {
        const url = await createRealtimeUrl();
        if (stopped) return;
        socket = new WebSocket(url);
        socket.onopen = () => {
          attempt = 0;
          setConnected(true);
          // Catch up on anything missed while disconnected.
          void queryClient.invalidateQueries({ queryKey: queryKeys.chats });
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
        };
        socket.onmessage = (msg) => {
          try {
            handleEvent(JSON.parse(String(msg.data)) as RealtimeEvent);
          } catch {
            // Ignore malformed frames.
          }
        };
        socket.onclose = () => {
          setConnected(false);
          socket = null;
          scheduleReconnect();
        };
        socket.onerror = () => {
          socket?.close();
        };
      } catch {
        setConnected(false);
        scheduleReconnect();
      }
    }

    void connect();
    const sub = AppState.addEventListener("change", (state) => {
      if (state === "active" && !socket && !stopped) {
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
  }, [enabled, handleEvent]);

  const value = useMemo<RealtimeContextValue>(
    () => ({
      connected,
      pendingMatch,
      showMatch,
      dismissMatch: () => setPendingMatch(null),
      setActiveChat: (userId) => {
        activeChat.current = userId;
      }
    }),
    [connected, pendingMatch, showMatch]
  );

  return <RealtimeContext.Provider value={value}>{children}</RealtimeContext.Provider>;
}

export function useRealtime(): RealtimeContextValue {
  const ctx = useContext(RealtimeContext);
  if (!ctx) {
    throw new Error("useRealtime must be used within RealtimeProvider");
  }
  return ctx;
}
