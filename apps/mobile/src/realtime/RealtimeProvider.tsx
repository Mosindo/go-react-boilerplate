import React, { createContext, useContext, useEffect, useRef, useState, type ReactNode } from "react";
import { AppState } from "react-native";
import { useQueryClient, type InfiniteData, type QueryClient } from "@tanstack/react-query";
import { API_BASE_URL, refreshAccessToken } from "../api/client";
import type { MatchSummary, Message, MessagesPage } from "../api/types";
import { queryKeys } from "../state/queryClient";
import { getSession } from "../state/session";
import { showToast } from "../ui/Toast";

type RealtimeEvent =
  | { type: "ready" }
  | { type: "message.created"; data: Message }
  | { type: "conversation.read"; data: { conversationId: string; readerId: string; lastReadAt: string } }
  | { type: "match.created"; data: MatchSummary }
  | { type: "match.removed"; data: { matchId: string } }
  | { type: "notification.created"; data: unknown };

const RealtimeContext = createContext<{ connected: boolean }>({ connected: false });

/**
 * People the user is liking right now from the discovery screen: the match
 * celebration is shown there, so the realtime toast is skipped (the event can
 * arrive before the HTTP response).
 */
export const likesInFlight = new Set<string>();

/** Inserts or replaces a message in the cached first page of a thread. */
export function upsertMessage(client: QueryClient, message: Message) {
  client.setQueryData<InfiniteData<MessagesPage>>(queryKeys.messages(message.conversationId), (old) => {
    if (!old || old.pages.length === 0) return old;
    const exists = old.pages.some((p) => p.messages.some((m) => m.id === message.id || (message.clientId && m.clientId === message.clientId)));
    const pages = old.pages.map((page, index) => {
      if (exists) {
        return {
          ...page,
          messages: page.messages.map((m) => (m.id === message.id || (message.clientId && m.clientId === message.clientId) ? message : m))
        };
      }
      return index === 0 ? { ...page, messages: [message, ...page.messages] } : page;
    });
    return { ...old, pages };
  });
}

function handle(client: QueryClient, event: RealtimeEvent, myId: string | undefined) {
  switch (event.type) {
    case "message.created":
      upsertMessage(client, event.data);
      void client.invalidateQueries({ queryKey: queryKeys.matches });
      break;
    case "conversation.read":
      if (event.data.readerId !== myId) {
        client.setQueryData<InfiniteData<MessagesPage>>(queryKeys.messages(event.data.conversationId), (old) =>
          old ? { ...old, pages: old.pages.map((p) => ({ ...p, otherLastReadAt: event.data.lastReadAt })) } : old
        );
      } else {
        void client.invalidateQueries({ queryKey: queryKeys.matches });
        void client.invalidateQueries({ queryKey: queryKeys.unread });
      }
      break;
    case "match.created":
      void client.invalidateQueries({ queryKey: queryKeys.matches });
      if (!likesInFlight.has(event.data.user.id)) {
        showToast(`Nouveau match avec ${event.data.user.firstName} !`, "success");
      }
      break;
    case "match.removed":
      void client.invalidateQueries({ queryKey: queryKeys.matches });
      void client.invalidateQueries({ queryKey: queryKeys.notifications });
      break;
    case "notification.created":
      void client.invalidateQueries({ queryKey: queryKeys.notifications });
      void client.invalidateQueries({ queryKey: queryKeys.unread });
      break;
    default:
      break;
  }
}

/**
 * Keeps one WebSocket open while signed in. The access token is sent as the
 * first frame (never in the URL). Reconnects with exponential backoff and
 * resynchronises caches after each reconnection.
 */
export function RealtimeProvider({ children }: { children: ReactNode }) {
  const client = useQueryClient();
  const [connected, setConnected] = useState(false);
  const socketRef = useRef<WebSocket | null>(null);
  const attemptsRef = useRef(0);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const stoppedRef = useRef(false);

  useEffect(() => {
    stoppedRef.current = false;
    const wsUrl = `${API_BASE_URL.replace(/^http/, "ws")}/ws`;

    const schedule = () => {
      if (stoppedRef.current) return;
      const delay = Math.min(30_000, 1000 * 2 ** attemptsRef.current);
      attemptsRef.current += 1;
      timerRef.current = setTimeout(connect, delay);
    };

    function connect() {
      const session = getSession();
      if (stoppedRef.current || !session || !API_BASE_URL) return;
      const socket = new WebSocket(wsUrl);
      socketRef.current = socket;
      socket.onopen = () => socket.send(JSON.stringify({ type: "auth", token: session.accessToken }));
      socket.onmessage = (message) => {
        try {
          const event = JSON.parse(String(message.data)) as RealtimeEvent;
          if (event.type === "ready") {
            attemptsRef.current = 0;
            setConnected(true);
            // Catch up on anything missed while disconnected.
            void client.invalidateQueries({ queryKey: queryKeys.matches });
            void client.invalidateQueries({ queryKey: queryKeys.unread });
            return;
          }
          handle(client, event, getSession()?.user.id);
        } catch {
          // Ignore malformed frames.
        }
      };
      socket.onclose = async (event) => {
        setConnected(false);
        if (socketRef.current === socket) socketRef.current = null;
        if (stoppedRef.current) return;
        if (event.code === 4401) {
          const ok = await refreshAccessToken();
          if (!ok) return;
        }
        schedule();
      };
      socket.onerror = () => {
        socket.close();
      };
    }

    connect();
    const sub = AppState.addEventListener("change", (state) => {
      if (state === "active" && !socketRef.current) {
        if (timerRef.current) clearTimeout(timerRef.current);
        attemptsRef.current = 0;
        connect();
      }
    });

    return () => {
      stoppedRef.current = true;
      sub.remove();
      if (timerRef.current) clearTimeout(timerRef.current);
      socketRef.current?.close();
      socketRef.current = null;
    };
  }, [client]);

  return <RealtimeContext.Provider value={{ connected }}>{children}</RealtimeContext.Provider>;
}

export function useRealtime() {
  return useContext(RealtimeContext);
}
