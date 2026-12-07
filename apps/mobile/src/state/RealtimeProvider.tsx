import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import { AppState } from "react-native";
import { connectRealtime, type RealtimeEvent, type RealtimeStatus } from "../api/realtime";
import type { Conversation, Message } from "../api/types";
import { queryClient } from "./AuthProvider";
import { keys, type MessagesData } from "./queries";
import { showToast } from "./toast";

type RealtimeContextValue = {
  status: RealtimeStatus;
  /** Matches already celebrated in-app (from a swipe) are not toasted again. */
  markMatchSeen: (matchId: string) => void;
  /** Navigation hook used when a toast action opens a conversation. */
  setOpenConversation: (fn: (conversationId: string, peerName: string) => void) => void;
};

const RealtimeContext = createContext<RealtimeContextValue>({
  status: "offline",
  markMatchSeen: () => undefined,
  setOpenConversation: () => undefined
});

function appendMessage(data: MessagesData | undefined, message: Message): MessagesData | undefined {
  if (!data || data.pages.length === 0) return data;
  const exists = data.pages.some((p) => p.messages.some((m) => m.id === message.id));
  if (exists) return data;
  const [newest, ...older] = data.pages;
  return { ...data, pages: [{ ...newest, messages: [...newest.messages, message] }, ...older] };
}

export function RealtimeProvider({ userId, children }: { userId: string; children: React.ReactNode }) {
  const [status, setStatus] = useState<RealtimeStatus>("connecting");
  const seenMatches = useRef(new Set<string>());
  const openConversation = useRef<(conversationId: string, peerName: string) => void>(() => undefined);

  useEffect(() => {
    const onEvent = (event: RealtimeEvent) => {
      switch (event.type) {
        case "message":
          queryClient.setQueryData<MessagesData>(keys.messages(event.conversationId), (d) => appendMessage(d, event.message));
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          break;
        case "read":
          queryClient.setQueryData<MessagesData>(keys.messages(event.conversationId), (d) =>
            d ? { ...d, pages: d.pages.map((p) => ({ ...p, peerLastReadAt: event.lastReadAt })) } : d
          );
          break;
        case "match":
          void queryClient.invalidateQueries({ queryKey: keys.conversations }).then(() => {
            if (seenMatches.current.has(event.matchId)) return;
            seenMatches.current.add(event.matchId);
            const conv = queryClient.getQueryData<Conversation[]>(keys.conversations)?.find((c) => c.id === event.conversationId);
            const name = conv?.peer.firstName ?? "quelqu'un";
            showToast(`Nouveau match avec ${name} !`, {
              tone: "success",
              actionLabel: "Écrire",
              onAction: () => openConversation.current(event.conversationId, name)
            });
          });
          break;
        case "unmatch":
          queryClient.removeQueries({ queryKey: keys.messages(event.conversationId) });
          void queryClient.invalidateQueries({ queryKey: keys.conversations });
          break;
        case "notification":
          void queryClient.invalidateQueries({ queryKey: keys.notifications });
          break;
        default:
          break;
      }
    };
    const disconnect = connectRealtime(onEvent, (s) => {
      setStatus(s);
      if (s === "online") {
        // Catch up on anything missed while disconnected.
        void queryClient.invalidateQueries({ queryKey: keys.conversations });
        void queryClient.invalidateQueries({ queryKey: keys.notifications });
      }
    });
    const sub = AppState.addEventListener("change", (state) => {
      if (state === "active") {
        void queryClient.invalidateQueries({ queryKey: keys.conversations });
        void queryClient.invalidateQueries({ queryKey: keys.notifications });
      }
    });
    return () => {
      disconnect();
      sub.remove();
    };
  }, [userId]);

  const markMatchSeen = useCallback((id: string) => {
    seenMatches.current.add(id);
  }, []);
  const setOpenConversation = useCallback((fn: (conversationId: string, peerName: string) => void) => {
    openConversation.current = fn;
  }, []);
  const value = useMemo(() => ({ status, markMatchSeen, setOpenConversation }), [status, markMatchSeen, setOpenConversation]);

  return <RealtimeContext.Provider value={value}>{children}</RealtimeContext.Provider>;
}

export function useRealtime(): RealtimeContextValue {
  return useContext(RealtimeContext);
}
