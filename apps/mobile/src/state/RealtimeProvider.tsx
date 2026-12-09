import React, { createContext, useContext, useEffect, useMemo, useState } from "react";
import { AppState } from "react-native";
import type { InfiniteData } from "@tanstack/react-query";
import { RealtimeConnection, type RealtimeEvent } from "../api/realtime";
import type { Conversation, MessagesPage, NotificationsPage } from "../api/types";
import { showToast } from "../ui/toast";
import { useAuth } from "./AuthProvider";
import { queryClient, queryKeys } from "./queryClient";

const StatusContext = createContext(false);
const ConnectionContext = createContext<RealtimeConnection | null>(null);

/** Applies a server event to the React Query cache. */
export function applyRealtimeEvent(event: RealtimeEvent, currentUserId: string | undefined) {
  switch (event.type) {
    case "message.created": {
      const msg = event.data;
      queryClient.setQueryData<InfiniteData<MessagesPage>>(queryKeys.messages(msg.conversationId), (old) => {
        if (!old || old.pages.length === 0) {
          return old;
        }
        const [first, ...rest] = old.pages;
        if (first.messages.some((m) => m.id === msg.id)) {
          return old;
        }
        return { ...old, pages: [{ ...first, messages: [...first.messages, msg] }, ...rest] };
      });
      queryClient.setQueryData<Conversation[]>(queryKeys.conversations, (old) => {
        if (!old) {
          return old;
        }
        const index = old.findIndex((c) => c.id === msg.conversationId);
        if (index < 0) {
          return old;
        }
        const conv = old[index];
        const updated: Conversation = {
          ...conv,
          lastMessage: msg,
          unreadCount: msg.senderId === currentUserId ? conv.unreadCount : conv.unreadCount + 1
        };
        return [updated, ...old.slice(0, index), ...old.slice(index + 1)];
      });
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      break;
    }
    case "conversation.read": {
      const { conversationId, readerId, readAt } = event.data;
      if (readerId === currentUserId) {
        queryClient.setQueryData<Conversation[]>(queryKeys.conversations, (old) =>
          old?.map((c) => (c.id === conversationId ? { ...c, unreadCount: 0 } : c))
        );
      } else {
        queryClient.setQueryData<InfiniteData<MessagesPage>>(queryKeys.messages(conversationId), (old) =>
          old ? { ...old, pages: old.pages.map((p, i) => (i === 0 ? { ...p, otherLastReadAt: readAt } : p)) } : old
        );
        queryClient.setQueryData<Conversation[]>(queryKeys.conversations, (old) =>
          old?.map((c) => (c.id === conversationId ? { ...c, otherLastReadAt: readAt } : c))
        );
      }
      break;
    }
    case "match.created":
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      break;
    case "match.removed":
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
      break;
    case "notification.created": {
      const n = event.data;
      queryClient.setQueryData<InfiniteData<NotificationsPage>>(queryKeys.notifications, (old) => {
        if (!old || old.pages.length === 0) {
          return old;
        }
        const [first, ...rest] = old.pages;
        const existed = first.notifications.find((x) => x.id === n.id);
        const list = [n, ...first.notifications.filter((x) => x.id !== n.id)];
        const unread = first.unreadCount + (existed && !existed.isRead ? 0 : 1);
        return { ...old, pages: [{ ...first, notifications: list, unreadCount: unread }, ...rest] };
      });
      if (n.type === "match") {
        showToast(n.body, "success");
      }
      break;
    }
  }
}

export function RealtimeProvider({ children }: { children: React.ReactNode }) {
  const { status, user } = useAuth();
  const connection = useMemo(() => new RealtimeConnection(), []);
  const [connected, setConnected] = useState(false);

  useEffect(() => connection.onStatus(setConnected), [connection]);

  useEffect(() => {
    if (status !== "signedIn") {
      connection.stop();
      return;
    }
    connection.start();
    const unsubscribe = connection.subscribe((event) => applyRealtimeEvent(event, user?.id));
    const appState = AppState.addEventListener("change", (state) => {
      if (state === "active") {
        connection.reconnectNow();
        void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      }
    });
    return () => {
      unsubscribe();
      appState.remove();
      connection.stop();
    };
  }, [connection, status, user?.id]);

  // After a reconnect, resynchronise anything that may have been missed.
  useEffect(() => {
    if (connected) {
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
    }
  }, [connected]);

  return (
    <ConnectionContext.Provider value={connection}>
      <StatusContext.Provider value={connected}>{children}</StatusContext.Provider>
    </ConnectionContext.Provider>
  );
}

export function useRealtimeStatus(): boolean {
  return useContext(StatusContext);
}
