import React, { createContext, useContext, useEffect, useRef, useState } from "react";
import { AppState } from "react-native";
import { useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { websocketUrl } from "../api/client";
import { realtimeApi } from "../api/endpoints";
import type { MatchSummary, MessagesPage, RealtimeEvent } from "../api/types";
import { queryKeys } from "../lib/queryKeys";

type RealtimeState = { connected: boolean };
type MatchListener = (match: MatchSummary) => void;

const RealtimeContext = createContext<RealtimeState>({ connected: false });
const matchListeners = new Set<MatchListener>();

/** Lets screens react to matches created by the other member's action. */
export function onRemoteMatch(listener: MatchListener): () => void {
  matchListeners.add(listener);
  return () => matchListeners.delete(listener);
}

export function useRealtime(): RealtimeState {
  return useContext(RealtimeContext);
}

/**
 * Keeps one WebSocket open while signed in and applies server events to the
 * React Query cache. Reconnects with exponential backoff and when the app
 * returns to the foreground; screens also poll slowly as a fallback.
 */
export function RealtimeProvider({ children, enabled }: { children: React.ReactNode; enabled: boolean }) {
  const client = useQueryClient();
  const [connected, setConnected] = useState(false);
  const socketRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    if (!enabled) {
      return;
    }
    let stopped = false;
    let attempt = 0;
    let timer: ReturnType<typeof setTimeout> | null = null;

    const handle = (event: RealtimeEvent) => {
      switch (event.type) {
        case "message.new": {
          const msg = event.data;
          client.setQueryData<InfiniteData<MessagesPage, string | null>>(queryKeys.messages(msg.matchId), (data) => {
            if (!data || data.pages.length === 0) return data;
            if (data.pages.some((p) => p.messages.some((m) => m.id === msg.id))) return data;
            const [first, ...rest] = data.pages;
            return { ...data, pages: [{ ...first, messages: [msg, ...first.messages] }, ...rest] };
          });
          void client.invalidateQueries({ queryKey: queryKeys.conversations });
          break;
        }
        case "conversation.read":
          void client.invalidateQueries({ queryKey: queryKeys.conversations });
          void client.invalidateQueries({ queryKey: queryKeys.conversation(event.data.matchId) });
          break;
        case "match.new":
          void client.invalidateQueries({ queryKey: queryKeys.conversations });
          void client.invalidateQueries({ queryKey: queryKeys.likes });
          matchListeners.forEach((l) => l(event.data));
          break;
        case "match.removed":
          void client.invalidateQueries({ queryKey: queryKeys.conversations });
          client.removeQueries({ queryKey: queryKeys.messages(event.data.matchId) });
          client.removeQueries({ queryKey: queryKeys.conversation(event.data.matchId) });
          break;
        case "notification.new":
          void client.invalidateQueries({ queryKey: queryKeys.notifications });
          if (event.data.type === "like") {
            void client.invalidateQueries({ queryKey: queryKeys.likes });
          }
          break;
      }
    };

    const schedule = () => {
      if (stopped || timer) return;
      const delay = Math.min(30_000, 1000 * 2 ** attempt);
      attempt++;
      timer = setTimeout(() => {
        timer = null;
        void connect();
      }, delay);
    };

    const connect = async () => {
      if (stopped || socketRef.current) return;
      try {
        const ticket = await realtimeApi.ticket();
        if (stopped) return;
        const ws = new WebSocket(websocketUrl(`/realtime?ticket=${encodeURIComponent(ticket)}`));
        socketRef.current = ws;
        ws.onopen = () => {
          attempt = 0;
          setConnected(true);
          // Catch up on anything missed while disconnected or connecting.
          void client.invalidateQueries({ queryKey: queryKeys.conversations });
          void client.invalidateQueries({ queryKey: queryKeys.notifications });
          void client.invalidateQueries({ queryKey: queryKeys.likes });
        };
        ws.onmessage = (msg) => {
          try {
            handle(JSON.parse(String(msg.data)) as RealtimeEvent);
          } catch {
            // Ignore malformed events.
          }
        };
        ws.onclose = () => {
          socketRef.current = null;
          setConnected(false);
          schedule();
        };
        ws.onerror = () => ws.close();
      } catch {
        socketRef.current = null;
        schedule();
      }
    };

    void connect();
    const sub = AppState.addEventListener("change", (state) => {
      if (state === "active" && !socketRef.current) {
        attempt = 0;
        if (timer) {
          clearTimeout(timer);
          timer = null;
        }
        void connect();
      }
    });

    return () => {
      stopped = true;
      sub.remove();
      if (timer) clearTimeout(timer);
      socketRef.current?.close();
      socketRef.current = null;
      setConnected(false);
    };
  }, [enabled, client]);

  return <RealtimeContext.Provider value={{ connected }}>{children}</RealtimeContext.Provider>;
}
