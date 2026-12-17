import { useQueryClient, type InfiniteData } from "@tanstack/react-query";
import React, { createContext, useContext, useEffect, useRef, useState } from "react";
import { AppState } from "react-native";
import { realtimeUrl } from "../api/client";
import { realtimeApi } from "../api/endpoints";
import type { MessagesPage, RealtimeEvent } from "../api/types";
import { celebratedMatches, pendingLikes } from "../lib/events";
import { toast } from "../ui";
import { keys, upsertMessage } from "./queries";

type RealtimeContextValue = { connected: boolean };
const RealtimeContext = createContext<RealtimeContextValue>({ connected: false });

const BACKOFF_MS = [1000, 2000, 5000, 10000, 30000];

/**
 * Keeps one WebSocket open while the app is in the foreground and applies
 * server events to the React Query cache. When disconnected, screens fall
 * back to polling (see `connected`).
 */
export function RealtimeProvider({ userId, children }: { userId: string; children: React.ReactNode }) {
  const queryClient = useQueryClient();
  const [connected, setConnected] = useState(false);
  const socketRef = useRef<WebSocket | null>(null);
  const attemptRef = useRef(0);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const activeRef = useRef(true);

  useEffect(() => {
    activeRef.current = true;

    const handle = (event: RealtimeEvent) => {
      switch (event.type) {
        case "ready":
          // Resynchronise anything missed while offline.
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          void queryClient.invalidateQueries({ queryKey: keys.notifications });
          void queryClient.invalidateQueries({ queryKey: ["messages"] });
          break;
        case "message.new":
          queryClient.setQueryData<InfiniteData<MessagesPage>>(keys.messages(event.data.conversationId), (old) => upsertMessage(old, event.data));
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          break;
        case "conversation.read":
          if (event.data.userId !== userId) {
            queryClient.setQueryData<InfiniteData<MessagesPage>>(keys.messages(event.data.conversationId), (old) =>
              old ? { ...old, pages: old.pages.map((p, i) => (i === 0 ? { ...p, otherLastReadAt: event.data.readAt } : p)) } : old
            );
          }
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          break;
        case "match.new":
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          if (!celebratedMatches.has(event.data.id) && !pendingLikes.has(event.data.user.id)) {
            celebratedMatches.add(event.data.id);
            toast(`Nouveau match avec ${event.data.user.firstName || "quelqu'un"} !`, "success");
          }
          break;
        case "match.removed":
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          queryClient.removeQueries({ queryKey: keys.messages(event.data.conversationId) });
          queryClient.removeQueries({ queryKey: keys.conversation(event.data.conversationId) });
          break;
        case "notification.new":
          void queryClient.invalidateQueries({ queryKey: keys.notifications });
          break;
      }
    };

    const schedule = () => {
      if (!activeRef.current || timerRef.current) return;
      const delay = BACKOFF_MS[Math.min(attemptRef.current, BACKOFF_MS.length - 1)];
      attemptRef.current += 1;
      timerRef.current = setTimeout(() => {
        timerRef.current = null;
        void connect();
      }, delay);
    };

    const connect = async () => {
      if (!activeRef.current || socketRef.current) return;
      try {
        const { ticket } = await realtimeApi.ticket();
        if (!activeRef.current) return;
        const socket = new WebSocket(realtimeUrl(ticket));
        socketRef.current = socket;
        socket.onopen = () => {
          attemptRef.current = 0;
          setConnected(true);
        };
        socket.onmessage = (msg) => {
          try {
            handle(JSON.parse(String(msg.data)) as RealtimeEvent);
          } catch {
            // Ignore malformed frames.
          }
        };
        socket.onclose = () => {
          socketRef.current = null;
          setConnected(false);
          schedule();
        };
        socket.onerror = () => socket.close();
      } catch {
        schedule();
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
        attemptRef.current = 0;
        void connect();
      } else if (state === "background") {
        disconnect();
      }
    });

    return () => {
      activeRef.current = false;
      sub.remove();
      disconnect();
    };
  }, [queryClient, userId]);

  return <RealtimeContext.Provider value={{ connected }}>{children}</RealtimeContext.Provider>;
}

export function useRealtime(): RealtimeContextValue {
  return useContext(RealtimeContext);
}
