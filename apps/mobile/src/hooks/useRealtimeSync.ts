import { useEffect, useRef, useState } from "react";
import { AppState } from "react-native";
import { realtime, type RealtimeEvent } from "../api/realtime";
import type { MatchInfo } from "../api/types";
import { emitDeckEvent } from "../screens/discover/deckEvents";
import { showToast } from "../ui";
import { getActiveConversation } from "./activeConversation";
import { keys, queryClient } from "./queryClient";
import { bumpConversation, receiveMessage, setPeerRead } from "./queries";

/**
 * Applies realtime events to the React Query cache so every screen updates
 * instantly, and refetches everything after a reconnection to recover
 * events missed while offline.
 */
export function useRealtimeSync(currentUserId: string | null, onMatch: (match: MatchInfo) => void) {
  const onMatchRef = useRef(onMatch);
  onMatchRef.current = onMatch;
  const [connected, setConnected] = useState(realtime.isConnected());

  useEffect(() => {
    if (!currentUserId) {
      return undefined;
    }
    let wasConnected = realtime.isConnected();

    const unsubscribeStatus = realtime.onStatus((isConnected) => {
      setConnected(isConnected);
      if (isConnected && !wasConnected) {
        void queryClient.invalidateQueries({ queryKey: keys.conversations });
        void queryClient.invalidateQueries({ queryKey: ["conversation"] });
        void queryClient.invalidateQueries({ queryKey: ["messages"] });
        void queryClient.invalidateQueries({ queryKey: keys.notifications });
        void queryClient.invalidateQueries({ queryKey: keys.likes });
      }
      wasConnected = isConnected;
    });

    const unsubscribe = realtime.subscribe((event: RealtimeEvent) => {
      switch (event.type) {
        case "message.new": {
          const message = event.data;
          queryClient.setQueryData(keys.messages(message.conversationId), (data: Parameters<typeof receiveMessage>[0]) =>
            receiveMessage(data, message)
          );
          const next = bumpConversation(queryClient.getQueryData(keys.conversations), message, currentUserId, getActiveConversation());
          if (next) {
            queryClient.setQueryData(keys.conversations, next);
          } else {
            void queryClient.invalidateQueries({ queryKey: keys.conversations });
          }
          break;
        }
        case "conversation.read": {
          if (event.data.userId !== currentUserId) {
            queryClient.setQueryData(keys.messages(event.data.conversationId), (data: Parameters<typeof setPeerRead>[0]) =>
              setPeerRead(data, event.data.readAt)
            );
          }
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          break;
        }
        case "match.new":
          emitDeckEvent({ type: "removed", userId: event.data.profile.userId });
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          void queryClient.invalidateQueries({ queryKey: keys.likes });
          onMatchRef.current(event.data);
          break;
        case "match.removed":
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          void queryClient.invalidateQueries({ queryKey: ["conversation"] });
          void queryClient.invalidateQueries({ queryKey: keys.endedMatches });
          break;
        case "like.removed":
          void queryClient.invalidateQueries({ queryKey: keys.likes });
          void queryClient.invalidateQueries({ queryKey: keys.notifications });
          break;
        case "notification.new":
          void queryClient.invalidateQueries({ queryKey: keys.notifications });
          if (event.data.type === "like.received") {
            void queryClient.invalidateQueries({ queryKey: keys.likes });
            showToast("Quelqu'un vous a liké 💛");
          }
          break;
        default:
          break;
      }
    });

    const appState = AppState.addEventListener("change", (state) => {
      if (state === "active") {
        realtime.reconnect();
      }
    });

    return () => {
      unsubscribe();
      unsubscribeStatus();
      appState.remove();
    };
  }, [currentUserId]);

  return connected;
}
