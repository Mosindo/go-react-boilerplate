import React, { createContext, useContext, useEffect, useRef, useState } from "react";
import { AppState } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { realtimeUrl } from "../api/config";
import { realtimeApi } from "../api/endpoints";
import { queryKeys } from "../hooks/queryClient";
import { setOtherLastReadAt, upsertMessage, type MessagesCache } from "../hooks/queries";
import { showToast } from "../ui";
import { announcedMatches, emitRealtimeEvent, type RealtimeEvent } from "./events";

const RealtimeContext = createContext<{ connected: boolean }>({ connected: false });

export function useRealtimeStatus() {
  return useContext(RealtimeContext);
}

/**
 * Keeps one WebSocket open while the app is in the foreground and applies
 * server events to the React Query cache. REST stays the source of truth:
 * on reconnect, lists are refetched to catch up on anything missed.
 */
export function RealtimeProvider({ children }: { children: React.ReactNode }) {
  const client = useQueryClient();
  const [connected, setConnected] = useState(false);
  const socketRef = useRef<WebSocket | null>(null);
  const retryRef = useRef(0);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const activeRef = useRef(true);

  useEffect(() => {
    const apply = (event: RealtimeEvent) => {
      switch (event.type) {
        case "message.new":
          client.setQueryData<MessagesCache>(queryKeys.messages(event.data.conversationId), (cache) =>
            upsertMessage(cache, event.data)
          );
          void client.invalidateQueries({ queryKey: queryKeys.conversations });
          break;
        case "conversation.read":
          client.setQueryData<MessagesCache>(queryKeys.messages(event.data.conversationId), (cache) =>
            setOtherLastReadAt(cache, event.data.readAt)
          );
          break;
        case "match.new":
          void client.invalidateQueries({ queryKey: queryKeys.conversations });
          // The swiper also gets the match in the HTTP response (and sees the
          // match modal); the socket event can arrive first, so wait a moment.
          setTimeout(() => {
            if (!announcedMatches.has(event.data.id)) {
              announcedMatches.add(event.data.id);
              showToast(`Nouveau match avec ${event.data.user.firstName} !`, "success");
            }
          }, 1500);
          break;
        case "match.removed":
          void client.invalidateQueries({ queryKey: queryKeys.conversations });
          break;
        case "notification.new":
          void client.invalidateQueries({ queryKey: queryKeys.notifications });
          break;
        default:
          break;
      }
      emitRealtimeEvent(event);
    };

    const scheduleReconnect = () => {
      if (!activeRef.current || timerRef.current) {
        return;
      }
      const delay = Math.min(30_000, 1000 * 2 ** retryRef.current) + Math.random() * 500;
      retryRef.current += 1;
      timerRef.current = setTimeout(() => {
        timerRef.current = null;
        void connect();
      }, delay);
    };

    const connect = async () => {
      if (!activeRef.current || socketRef.current) {
        return;
      }
      let ticket: string;
      try {
        ticket = await realtimeApi.ticket();
      } catch {
        scheduleReconnect();
        return;
      }
      if (!activeRef.current) {
        return;
      }
      const socket = new WebSocket(realtimeUrl(ticket));
      socketRef.current = socket;
      socket.onopen = () => {
        retryRef.current = 0;
        setConnected(true);
        // Catch up on anything that happened while disconnected.
        void client.invalidateQueries({ queryKey: queryKeys.conversations });
        void client.invalidateQueries({ queryKey: queryKeys.notifications });
        void client.invalidateQueries({ queryKey: ["messages"] });
      };
      socket.onmessage = (message) => {
        try {
          apply(JSON.parse(String(message.data)) as RealtimeEvent);
        } catch {
          // Ignore malformed frames.
        }
      };
      socket.onclose = () => {
        if (socketRef.current === socket) {
          socketRef.current = null;
        }
        setConnected(false);
        scheduleReconnect();
      };
      socket.onerror = () => socket.close();
    };

    const disconnect = () => {
      if (timerRef.current) {
        clearTimeout(timerRef.current);
        timerRef.current = null;
      }
      const socket = socketRef.current;
      socketRef.current = null;
      socket?.close();
      setConnected(false);
    };

    activeRef.current = true;
    void connect();
    const subscription = AppState.addEventListener("change", (appState) => {
      if (appState === "active") {
        activeRef.current = true;
        retryRef.current = 0;
        void connect();
      } else if (appState === "background") {
        activeRef.current = false;
        disconnect();
      }
    });

    return () => {
      activeRef.current = false;
      subscription.remove();
      disconnect();
    };
  }, [client]);

  return <RealtimeContext.Provider value={{ connected }}>{children}</RealtimeContext.Provider>;
}
