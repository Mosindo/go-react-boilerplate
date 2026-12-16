import React, { createContext, useContext, useEffect, useRef, useState } from "react";
import { AppState } from "react-native";
import { API_BASE_URL } from "../api/client";
import { realtimeApi } from "../api/endpoints";
import type { RealtimeEvent } from "../api/types";
import { applyReadReceipt, touchMatchList, upsertMessage } from "../features/matches/cache";
import { openChat } from "../navigation/navigationRef";
import { showToast } from "../ui";
import { queryClient, queryKeys } from "./queryClient";

type Status = "connecting" | "online" | "offline";
const RealtimeContext = createContext<Status>("offline");

function socketUrl(ticket: string): string {
  return `${API_BASE_URL.replace(/^http/, "ws")}/realtime?ticket=${encodeURIComponent(ticket)}`;
}

function handleEvent(event: RealtimeEvent, userId: string) {
  switch (event.type) {
    case "message.created":
      if (event.data) {
        upsertMessage(event.data);
        touchMatchList(event.data, userId);
      } else {
        void queryClient.invalidateQueries({ queryKey: ["messages"] });
        void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      }
      break;
    case "messages.read":
      if (event.data) {
        applyReadReceipt(event.data);
      }
      break;
    case "match.created":
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      break;
    case "match.removed":
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      if (event.data?.matchId) {
        queryClient.removeQueries({ queryKey: queryKeys.messages(event.data.matchId) });
        void queryClient.invalidateQueries({ queryKey: queryKeys.match(event.data.matchId) });
      }
      break;
    case "notification.created":
      void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
      if (event.data?.type === "match") {
        const matchId = event.data.data.matchId;
        showToast(event.data.body, "success", matchId ? () => openChat(matchId) : undefined);
      }
      break;
    default:
      break;
  }
}

/**
 * Keeps one WebSocket open while the app is in the foreground. Events update
 * the React Query cache in place; after a reconnection everything is
 * refetched so nothing missed while offline is lost.
 */
export function RealtimeProvider({ userId, children }: { userId: string; children: React.ReactNode }) {
  const [status, setStatus] = useState<Status>("connecting");
  const socketRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    let disposed = false;
    let attempt = 0;
    let retryTimer: ReturnType<typeof setTimeout> | null = null;
    let hadConnection = false;

    const scheduleReconnect = () => {
      if (disposed || AppState.currentState === "background") {
        return;
      }
      const delay = Math.min(30_000, 1000 * 2 ** attempt) + Math.random() * 500;
      attempt += 1;
      retryTimer = setTimeout(connect, delay);
    };

    async function connect() {
      if (disposed || socketRef.current) {
        return;
      }
      setStatus("connecting");
      try {
        const { ticket } = await realtimeApi.ticket();
        if (disposed) {
          return;
        }
        const socket = new WebSocket(socketUrl(ticket));
        socketRef.current = socket;
        socket.onmessage = (message) => {
          try {
            const event = JSON.parse(String(message.data)) as RealtimeEvent;
            if (event.type === "ready") {
              attempt = 0;
              setStatus("online");
              if (hadConnection) {
                void queryClient.invalidateQueries();
              }
              hadConnection = true;
              return;
            }
            handleEvent(event, userId);
          } catch {
            // Ignore malformed frames.
          }
        };
        socket.onclose = () => {
          if (socketRef.current === socket) {
            socketRef.current = null;
          }
          setStatus("offline");
          scheduleReconnect();
        };
        socket.onerror = () => socket.close();
      } catch {
        setStatus("offline");
        scheduleReconnect();
      }
    }

    void connect();

    const subscription = AppState.addEventListener("change", (state) => {
      if (state === "active") {
        if (!socketRef.current) {
          if (retryTimer) {
            clearTimeout(retryTimer);
          }
          attempt = 0;
          void connect();
        }
      } else if (state === "background") {
        socketRef.current?.close();
      }
    });

    return () => {
      disposed = true;
      subscription.remove();
      if (retryTimer) {
        clearTimeout(retryTimer);
      }
      socketRef.current?.close();
      socketRef.current = null;
    };
  }, [userId]);

  return <RealtimeContext.Provider value={status}>{children}</RealtimeContext.Provider>;
}

export function useRealtimeStatus(): Status {
  return useContext(RealtimeContext);
}
