import { useEffect } from "react";
import { AppState } from "react-native";
import { useQueryClient, type InfiniteData, type QueryClient } from "@tanstack/react-query";
import { RealtimeConnection, type RealtimeEvent } from "../api/realtime";
import type { AppNotification, MessagesPage } from "../api/types";
import { showToast } from "../ui";
import { queryKeys } from "./queryClient";
import { useMatchModal } from "./useMatchModal";

export const conversationRemovedKey = (conversationId: string) => ["conversation-removed", conversationId] as const;

function addMessageToCache(client: QueryClient, event: Extract<RealtimeEvent, { type: "message.created" }>) {
  const message = event.data;
  client.setQueryData<InfiniteData<MessagesPage, string | null>>(
    queryKeys.messages(message.conversationId),
    (data) => {
      if (!data || data.pages.length === 0) return data;
      if (data.pages.some((page) => page.messages.some((item) => item.id === message.id))) return data;
      const [first, ...rest] = data.pages;
      return { ...data, pages: [{ ...first, messages: [message, ...first.messages] }, ...rest] };
    }
  );
}

function handleEvent(
  client: QueryClient,
  event: RealtimeEvent,
  myUserId: string,
  showMatch: ReturnType<typeof useMatchModal>["showMatch"]
) {
  switch (event.type) {
    case "message.created":
      addMessageToCache(client, event);
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
      void client.invalidateQueries({ queryKey: queryKeys.badges });
      return;
    case "conversation.read":
      if (event.data.userId !== myUserId) {
        client.setQueryData<InfiniteData<MessagesPage, string | null>>(
          queryKeys.messages(event.data.conversationId),
          (data) =>
            data
              ? {
                  ...data,
                  pages: data.pages.map((page) => ({ ...page, otherLastReadAt: event.data.readAt }))
                }
              : data
        );
      } else {
        void client.invalidateQueries({ queryKey: queryKeys.conversations });
        void client.invalidateQueries({ queryKey: queryKeys.badges });
      }
      return;
    case "conversation.removed":
      client.setQueryData(conversationRemovedKey(event.data.conversationId), true);
      client.removeQueries({ queryKey: queryKeys.messages(event.data.conversationId) });
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
      void client.invalidateQueries({ queryKey: queryKeys.badges });
      return;
    case "match.created":
      showMatch(event.data);
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
      void client.invalidateQueries({ queryKey: queryKeys.likes });
      void client.invalidateQueries({ queryKey: queryKeys.badges });
      return;
    case "notification.created": {
      const notification: AppNotification = event.data;
      void client.invalidateQueries({ queryKey: queryKeys.notifications });
      void client.invalidateQueries({ queryKey: queryKeys.badges });
      if (notification.type === "like") {
        void client.invalidateQueries({ queryKey: queryKeys.likes });
        showToast(notification.title, "info");
      }
      return;
    }
  }
}

/** Keeps a WebSocket open while signed in and mirrors server events into the React Query cache. */
export function useRealtime(myUserId: string | null) {
  const client = useQueryClient();
  const { showMatch } = useMatchModal();

  useEffect(() => {
    if (!myUserId) return;
    const connection = new RealtimeConnection({
      onEvent: (event) => handleEvent(client, event, myUserId, showMatch),
      onReady: () => {
        void client.invalidateQueries({ queryKey: queryKeys.conversations });
        void client.invalidateQueries({ queryKey: queryKeys.badges });
        void client.invalidateQueries({ queryKey: queryKeys.notifications });
        void client.invalidateQueries({ queryKey: ["messages"] });
      }
    });
    connection.start();
    const subscription = AppState.addEventListener("change", (state) => {
      if (state === "active") {
        connection.reconnectNow();
        void client.invalidateQueries({ queryKey: queryKeys.badges });
      }
    });
    return () => {
      subscription.remove();
      connection.stop();
    };
  }, [client, myUserId, showMatch]);
}
