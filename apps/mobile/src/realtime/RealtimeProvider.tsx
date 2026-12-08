import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import { AppState } from "react-native";
import { useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { API_BASE_URL } from "../api/client";
import { queryKeys } from "../api/queryKeys";
import { realtimeApi } from "../api/social";
import type { MatchInfo, Message, MessagesPage } from "../api/types";

type ServerEvent =
  | { type: "ready" }
  | { type: "message.new"; data: Message }
  | { type: "message.read"; data: { matchId: string; userId: string; readAt: string } }
  | { type: "match.new"; data: MatchInfo }
  | { type: "match.ended"; data: { matchId: string } }
  | { type: "notification.new" }
  | { type: "notification.unread" };

type RealtimeContextValue = {
  connected: boolean;
  /** Last match announced in realtime (used for the "It's a match" overlay). */
  lastMatch: MatchInfo | null;
  showMatch: (match: MatchInfo) => void;
  dismissMatch: () => void;
};

const RealtimeContext = createContext<RealtimeContextValue>({
  connected: false,
  lastMatch: null,
  showMatch: () => undefined,
  dismissMatch: () => undefined
});

function wsUrl(ticket: string): string {
  return `${API_BASE_URL.replace(/^http/, "ws")}/realtime?ticket=${encodeURIComponent(ticket)}`;
}

/**
 * Keeps one WebSocket open while the app is in the foreground. Events are used
 * to patch or invalidate React Query caches; REST stays the source of truth, so
 * a missed event is healed by the next refetch.
 */
export function RealtimeProvider({ children }: { children: React.ReactNode }) {
  const queryClient = useQueryClient();
  const [connected, setConnected] = useState(false);
  const [lastMatch, setLastMatch] = useState<MatchInfo | null>(null);
  const socketRef = useRef<WebSocket | null>(null);
  const retryRef = useRef(0);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const activeRef = useRef(true);
  const announcedRef = useRef(new Set<string>());

  // Each match is celebrated once, whether it comes from the swipe response or
  // from the realtime event.
  const showMatch = useCallback((match: MatchInfo) => {
    if (announcedRef.current.has(match.id)) {
      return;
    }
    announcedRef.current.add(match.id);
    setLastMatch(match);
  }, []);

  useEffect(() => {
    activeRef.current = true;

    const handle = (event: ServerEvent) => {
      switch (event.type) {
        case "message.new": {
          const msg = event.data;
          queryClient.setQueryData<InfiniteData<MessagesPage>>(queryKeys.messages(msg.matchId), (data) => {
            if (!data || data.pages.length === 0) {
              return data;
            }
            const [first, ...rest] = data.pages;
            if (first.messages.some((m) => m.id === msg.id)) {
              return data;
            }
            return { ...data, pages: [{ ...first, messages: [msg, ...first.messages] }, ...rest] };
          });
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          break;
        }
        case "message.read":
          queryClient.setQueryData<InfiniteData<MessagesPage>>(queryKeys.messages(event.data.matchId), (data) =>
            data ? { ...data, pages: data.pages.map((p, i) => (i === 0 ? { ...p, otherLastReadAt: event.data.readAt } : p)) } : data
          );
          break;
        case "match.new":
          showMatch(event.data);
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          break;
        case "match.ended":
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          void queryClient.invalidateQueries({ queryKey: queryKeys.match(event.data.matchId) });
          void queryClient.invalidateQueries({ queryKey: queryKeys.messages(event.data.matchId) });
          break;
        case "notification.new":
        case "notification.unread":
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
          break;
        default:
          break;
      }
    };

    const scheduleReconnect = () => {
      if (!activeRef.current || AppState.currentState !== "active") {
        return;
      }
      const delay = Math.min(30_000, 1000 * 2 ** retryRef.current);
      retryRef.current += 1;
      timerRef.current = setTimeout(connect, delay);
    };

    const connect = async () => {
      if (!activeRef.current || socketRef.current) {
        return;
      }
      try {
        const { ticket } = await realtimeApi.ticket();
        if (!activeRef.current) {
          return;
        }
        const socket = new WebSocket(wsUrl(ticket));
        socketRef.current = socket;
        socket.onopen = () => {
          retryRef.current = 0;
          setConnected(true);
          // Catch up on anything missed while disconnected.
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
        };
        socket.onmessage = (msg) => {
          try {
            handle(JSON.parse(String(msg.data)) as ServerEvent);
          } catch {
            // Ignore malformed frames.
          }
        };
        socket.onclose = () => {
          socketRef.current = null;
          setConnected(false);
          scheduleReconnect();
        };
        socket.onerror = () => socket.close();
      } catch {
        socketRef.current = null;
        scheduleReconnect();
      }
    };

    const disconnect = () => {
      if (timerRef.current) {
        clearTimeout(timerRef.current);
        timerRef.current = null;
      }
      const socket = socketRef.current;
      socketRef.current = null;
      if (socket) {
        socket.onclose = null;
        socket.close();
      }
      setConnected(false);
    };

    void connect();
    const sub = AppState.addEventListener("change", (state) => {
      if (state === "active") {
        retryRef.current = 0;
        void connect();
      } else {
        disconnect();
      }
    });

    return () => {
      activeRef.current = false;
      sub.remove();
      disconnect();
    };
  }, [queryClient, showMatch]);

  const value = useMemo(
    () => ({ connected, lastMatch, showMatch, dismissMatch: () => setLastMatch(null) }),
    [connected, lastMatch, showMatch]
  );

  return <RealtimeContext.Provider value={value}>{children}</RealtimeContext.Provider>;
}

export function useRealtime(): RealtimeContextValue {
  return useContext(RealtimeContext);
}
