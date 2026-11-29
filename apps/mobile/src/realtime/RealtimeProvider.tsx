import { useEffect } from "react";
import { AppState } from "react-native";
import { refreshSession } from "../api/client";
import { websocketUrl } from "../api/config";
import { queryClient, queryKeys } from "../api/queryClient";
import type { Match, Message, ReadEvent } from "../api/types";
import { celebrateMatch } from "../state/celebration";
import { appendMessage, setPeerReadAt } from "../state/matching";
import { useSession } from "../state/session";
import { sessionStore } from "../store/session";

type ServerEvent =
  | { type: "ready" }
  | { type: "message.created"; data: Message }
  | { type: "conversation.read"; data: ReadEvent }
  | { type: "match.created"; data: Match }
  | { type: "match.ended"; data: { matchId: string; conversationId: string } }
  | { type: "notification.created"; data: unknown };

function handleEvent(event: ServerEvent, myUserId: string) {
  switch (event.type) {
    case "message.created":
      appendMessage(event.data);
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      break;
    case "conversation.read":
      if (event.data.readerId !== myUserId) setPeerReadAt(event.data.conversationId, event.data.readAt);
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      break;
    case "match.created":
      celebrateMatch(event.data);
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      void queryClient.invalidateQueries({ queryKey: queryKeys.likes });
      break;
    case "match.ended":
      queryClient.removeQueries({ queryKey: queryKeys.messages(event.data.conversationId) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      break;
    case "notification.created":
      void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
      void queryClient.invalidateQueries({ queryKey: queryKeys.likes });
      break;
    default:
      break;
  }
}

/**
 * Keeps one authenticated WebSocket open while signed in, with exponential
 * backoff, token refresh on auth failure and reconnect on app foreground.
 * Missed events are recovered because every screen refetches on mount.
 */
export function RealtimeConnection() {
  const session = useSession();
  const userId = session?.user.id ?? null;

  useEffect(() => {
    if (!userId) return;
    let socket: WebSocket | null = null;
    let attempt = 0;
    let timer: ReturnType<typeof setTimeout> | null = null;
    let disposed = false;

    const schedule = () => {
      if (disposed) return;
      const delay = Math.min(30_000, 1000 * 2 ** attempt) + Math.random() * 500;
      attempt += 1;
      timer = setTimeout(connect, delay);
    };

    function connect() {
      if (disposed) return;
      const token = sessionStore.get()?.accessToken;
      if (!token) return;
      const ws = new WebSocket(websocketUrl());
      socket = ws;
      ws.onopen = () => ws.send(JSON.stringify({ type: "auth", token }));
      ws.onmessage = (msg) => {
        try {
          const event = JSON.parse(String(msg.data)) as ServerEvent;
          if (event.type === "ready") {
            attempt = 0;
            // Catch up on anything missed while disconnected.
            void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
            void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
            return;
          }
          handleEvent(event, userId as string);
        } catch {
          // Ignore malformed frames.
        }
      };
      ws.onclose = (ev) => {
        if (socket === ws) socket = null;
        if (disposed) return;
        if (ev.code === 4401) {
          void refreshSession().then((ok) => (ok ? schedule() : undefined));
          return;
        }
        schedule();
      };
    }

    connect();
    const sub = AppState.addEventListener("change", (state) => {
      if (state === "active" && !socket && !disposed) {
        if (timer) clearTimeout(timer);
        attempt = 0;
        connect();
      }
    });

    return () => {
      disposed = true;
      sub.remove();
      if (timer) clearTimeout(timer);
      socket?.close();
    };
  }, [userId]);

  return null;
}
