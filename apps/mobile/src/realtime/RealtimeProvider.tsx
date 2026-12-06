import React, { createContext, useContext, useEffect, useMemo, useRef, useState } from "react";
import { AppState } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import type { AppNotification, Match, Message, ReadEvent } from "../api/types";
import { useAuth } from "../auth/AuthProvider";
import { insertMessage, keys, patchConversation, removeConversationByMatch, setOtherLastReadAt } from "../hooks/queries";
import { showToast } from "../ui/toast";
import { isMatchAcknowledged } from "./acknowledged";
import { RealtimeClient, type RealtimeEvent } from "./RealtimeClient";

type RealtimeContextValue = {
  connected: boolean;
  subscribe: (listener: (event: RealtimeEvent) => void) => () => void;
  /** Conversation currently on screen: its messages are not counted as unread. */
  setActiveConversation: (id: string | null) => void;
};

const RealtimeContext = createContext<RealtimeContextValue | null>(null);

export function RealtimeProvider({ children }: { children: React.ReactNode }) {
  const { status, user, getAccessToken, refreshSession } = useAuth();
  const queryClient = useQueryClient();
  const [connected, setConnected] = useState(false);
  const activeConversation = useRef<string | null>(null);
  const clientRef = useRef<RealtimeClient | null>(null);

  if (!clientRef.current) {
    clientRef.current = new RealtimeClient({
      getToken: getAccessToken,
      refreshToken: refreshSession,
      onStatus: setConnected
    });
  }

  useEffect(() => {
    const client = clientRef.current;
    if (!client) {
      return;
    }
    if (status !== "signedIn") {
      client.stop();
      return;
    }
    client.start();
    const sub = AppState.addEventListener("change", (state) => {
      if (state === "active") {
        client.poke();
        void queryClient.invalidateQueries({ queryKey: keys.conversations });
        void queryClient.invalidateQueries({ queryKey: keys.notifications });
      }
    });
    return () => {
      sub.remove();
      client.stop();
    };
  }, [status, queryClient]);

  useEffect(() => {
    const client = clientRef.current;
    if (!client || !user) {
      return;
    }
    return client.subscribe((event) => {
      switch (event.type) {
        case "ready":
          // Catch up on anything missed while disconnected.
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          void queryClient.invalidateQueries({ queryKey: ["messages"] });
          break;
        case "message.new": {
          const message = event.data as Message;
          insertMessage(queryClient, message);
          const mine = message.senderId === user.id;
          const viewing = activeConversation.current === message.conversationId;
          patchConversation(queryClient, message.conversationId, (c) => ({
            ...c,
            lastMessage: message,
            unreadCount: mine || viewing ? c.unreadCount : c.unreadCount + 1
          }));
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          break;
        }
        case "conversation.read": {
          const read = event.data as ReadEvent;
          setOtherLastReadAt(queryClient, read.conversationId, read.readAt);
          patchConversation(queryClient, read.conversationId, (c) => ({ ...c, otherLastReadAt: read.readAt }));
          break;
        }
        case "match.new": {
          const match = event.data as Match;
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          // The swipe response may arrive after this event: give it a moment.
          setTimeout(() => {
            if (!isMatchAcknowledged(match.id)) {
              showToast(`Nouveau match avec ${match.profile.firstName} !`, "success");
            }
          }, 1200);
          break;
        }
        case "match.removed": {
          const { matchId } = event.data as { matchId: string };
          const removed = removeConversationByMatch(queryClient, matchId);
          if (removed) {
            queryClient.removeQueries({ queryKey: keys.messages(removed) });
            queryClient.removeQueries({ queryKey: keys.conversation(removed) });
          }
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          break;
        }
        case "notification.new": {
          const notification = event.data as AppNotification;
          void queryClient.invalidateQueries({ queryKey: keys.notifications });
          if (notification.type !== "match") {
            showToast(notification.title);
          }
          break;
        }
      }
    });
  }, [queryClient, user]);

  const value = useMemo<RealtimeContextValue>(
    () => ({
      connected,
      subscribe: (listener) => clientRef.current?.subscribe(listener) ?? (() => undefined),
      setActiveConversation: (id) => {
        activeConversation.current = id;
      }
    }),
    [connected]
  );

  return <RealtimeContext.Provider value={value}>{children}</RealtimeContext.Provider>;
}

export function useRealtime(): RealtimeContextValue {
  const ctx = useContext(RealtimeContext);
  if (!ctx) {
    throw new Error("useRealtime must be used within RealtimeProvider");
  }
  return ctx;
}
