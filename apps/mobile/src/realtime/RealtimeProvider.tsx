import { useEffect, useRef } from "react";
import { AppState, type AppStateStatus } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { queryKeys } from "../api/queryKeys";
import { createRealtimeTicket, realtimeUrl } from "../api/realtime";
import type { RealtimeEvent } from "../api/types";
import { showToast } from "../shared/ui";
import { addMessageToCache, markMessagesReadInCache, removeMatchFromCache } from "./cache";
import { getActiveConversation, setRealtimeConnected } from "./state";

const MAX_BACKOFF_MS = 30_000;

type RealtimeProviderProps = {
  userId: string;
  onOpenConversation: (matchId: string, name?: string) => void;
};

function parseEvent(raw: unknown): RealtimeEvent | null {
  if (typeof raw !== "string") {
    return null;
  }
  try {
    const parsed = JSON.parse(raw) as { type?: unknown; data?: unknown };
    return typeof parsed.type === "string" && parsed.data ? (parsed as RealtimeEvent) : null;
  } catch {
    return null;
  }
}

/**
 * Keeps one authenticated WebSocket open while the app is in the foreground and folds
 * server events into the React Query cache. Reconnects with exponential backoff.
 */
export function RealtimeProvider({ userId, onOpenConversation }: RealtimeProviderProps) {
  const queryClient = useQueryClient();
  const openConversation = useRef(onOpenConversation);

  useEffect(() => {
    openConversation.current = onOpenConversation;
  }, [onOpenConversation]);

  useEffect(() => {
    let socket: WebSocket | null = null;
    let retryTimer: ReturnType<typeof setTimeout> | null = null;
    let attempts = 0;
    let stopped = false;
    let foreground = AppState.currentState !== "background";

    function handleEvent(event: RealtimeEvent) {
      switch (event.type) {
        case "message.created": {
          const message = event.data;
          addMessageToCache(queryClient, message);
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          if (message.senderUserId !== userId && getActiveConversation() !== message.matchId) {
            const match = queryClient
              .getQueryData<{ id: string; user: { firstName: string } }[]>(queryKeys.matches)
              ?.find((item) => item.id === message.matchId);
            showToast({
              title: match ? `New message from ${match.user.firstName}` : "New message",
              body: message.body,
              onPress: () => openConversation.current(message.matchId, match?.user.firstName)
            });
          }
          break;
        }
        case "messages.read":
          markMessagesReadInCache(queryClient, event.data.matchId, event.data.readerUserId, event.data.readAt);
          break;
        case "match.created":
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
          showToast({
            title: "It's a match ✦",
            body: `You and ${event.data.user.firstName} like each other.`,
            tone: "success",
            onPress: () => openConversation.current(event.data.id, event.data.user.firstName)
          });
          break;
        case "match.removed":
          removeMatchFromCache(queryClient, event.data.matchId);
          break;
        case "notification.created":
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
          break;
      }
    }

    function scheduleReconnect() {
      if (stopped || !foreground || retryTimer) {
        return;
      }
      const delay = Math.min(MAX_BACKOFF_MS, 1000 * 2 ** attempts) + Math.random() * 500;
      attempts += 1;
      retryTimer = setTimeout(() => {
        retryTimer = null;
        void connect();
      }, delay);
    }

    async function connect() {
      if (stopped || !foreground || socket) {
        return;
      }
      try {
        const { ticket } = await createRealtimeTicket();
        if (stopped || !foreground) {
          return;
        }
        const ws = new WebSocket(realtimeUrl(ticket));
        socket = ws;
        ws.onopen = () => {
          attempts = 0;
          setRealtimeConnected(true);
          // Catch up on anything missed while disconnected.
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
        };
        ws.onmessage = (message) => {
          const event = parseEvent(message.data);
          if (event) {
            handleEvent(event);
          }
        };
        ws.onclose = () => {
          if (socket === ws) {
            socket = null;
          }
          setRealtimeConnected(false);
          scheduleReconnect();
        };
        ws.onerror = () => {
          ws.close();
        };
      } catch {
        scheduleReconnect();
      }
    }

    function disconnect() {
      if (retryTimer) {
        clearTimeout(retryTimer);
        retryTimer = null;
      }
      const current = socket;
      socket = null;
      current?.close();
      setRealtimeConnected(false);
    }

    const subscription = AppState.addEventListener("change", (state: AppStateStatus) => {
      const nextForeground = state !== "background";
      if (nextForeground === foreground) {
        return;
      }
      foreground = nextForeground;
      if (foreground) {
        attempts = 0;
        void connect();
      } else {
        disconnect();
      }
    });

    void connect();

    return () => {
      stopped = true;
      subscription.remove();
      disconnect();
    };
  }, [queryClient, userId]);

  return null;
}
