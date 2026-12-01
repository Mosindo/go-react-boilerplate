import React, { createContext, useContext, useEffect, useRef, useState } from "react";
import { AppState } from "react-native";
import { useQueryClient, type InfiniteData } from "@tanstack/react-query";
import { queryKeys } from "../api/queryKeys";
import { realtimeUrl } from "../api/realtime";
import type { MatchSummary, Message, MessagesPage } from "../api/types";
import { showToast } from "../ui/Toast";
import { useAuth } from "./auth";

type RealtimeContextValue = { connected: boolean };
const RealtimeContext = createContext<RealtimeContextValue>({ connected: false });

type ServerEvent =
  | { type: "message.created"; data: Message }
  | { type: "conversation.read"; data: { conversationId: string; userId: string; readAt: string } }
  | { type: "match.created"; data: MatchSummary }
  | { type: "match.removed"; data: { matchId: string } }
  | { type: "notification.created"; data: unknown };

/** Conversation currently on screen: suppresses toasts for it. */
let activeConversationId: string | null = null;
export function setActiveConversation(id: string | null) {
  activeConversationId = id;
}

/** Matches already celebrated in-app (the swiper sees a full-screen modal). */
const celebrated = new Set<string>();
export function markMatchCelebrated(matchId: string) {
  celebrated.add(matchId);
}

/**
 * Members liked in the last few seconds. The WebSocket event of a match can
 * arrive before the HTTP response of the like that created it; the swiper
 * gets the celebration screen, so the toast is skipped for them.
 */
const recentLikes = new Map<string, number>();
export function markRecentLike(userId: string) {
  recentLikes.set(userId, Date.now());
}
function likedRecently(userId: string): boolean {
  const at = recentLikes.get(userId);
  return at !== undefined && Date.now() - at < 15_000;
}

type NavigateToChat = (match: MatchSummary) => void;
let navigateToChat: NavigateToChat | null = null;
export function registerChatNavigator(fn: NavigateToChat | null) {
  navigateToChat = fn;
}

export function appendMessage(
  data: InfiniteData<MessagesPage, string | undefined> | undefined,
  message: Message
): InfiniteData<MessagesPage, string | undefined> | undefined {
  if (!data || data.pages.length === 0) {
    return data;
  }
  if (data.pages.some((p) => p.messages.some((m) => m.id === message.id))) {
    return data;
  }
  const [newest, ...rest] = data.pages;
  return { ...data, pages: [{ ...newest, messages: [...newest.messages, message] }, ...rest] };
}

export function RealtimeProvider({ children }: { children: React.ReactNode }) {
  const { status, user } = useAuth();
  const queryClient = useQueryClient();
  const [connected, setConnected] = useState(false);
  const socketRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    if (status !== "signedIn" || !user) {
      return;
    }
    let disposed = false;
    let retry = 0;
    let timer: ReturnType<typeof setTimeout> | null = null;

    const findMatch = (conversationId: string) =>
      queryClient.getQueryData<MatchSummary[]>(queryKeys.matches)?.find((m) => m.conversationId === conversationId);

    const handle = (event: ServerEvent) => {
      switch (event.type) {
        case "message.created": {
          const msg = event.data;
          queryClient.setQueryData<InfiniteData<MessagesPage, string | undefined>>(
            queryKeys.messages(msg.conversationId),
            (data) => appendMessage(data, msg)
          );
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          if (msg.senderUserId !== user.id && activeConversationId !== msg.conversationId) {
            const match = findMatch(msg.conversationId);
            const name = match?.user.firstName ?? "Un match";
            showToast(`${name} : ${msg.content.slice(0, 80)}`, "info", () => {
              if (match) navigateToChat?.(match);
            });
          }
          break;
        }
        case "conversation.read": {
          if (event.data.userId !== user.id) {
            queryClient.setQueryData<InfiniteData<MessagesPage, string | undefined>>(
              queryKeys.messages(event.data.conversationId),
              (data) =>
                data && data.pages.length > 0
                  ? {
                      ...data,
                      pages: [{ ...data.pages[0], otherLastReadAt: event.data.readAt }, ...data.pages.slice(1)]
                    }
                  : data
            );
          }
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          break;
        }
        case "match.created": {
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          if (!celebrated.has(event.data.id) && !likedRecently(event.data.user.userId)) {
            celebrated.add(event.data.id);
            const match = event.data;
            showToast(`Nouveau match avec ${match.user.firstName} ! Dites bonjour 👋`, "success", () =>
              navigateToChat?.(match)
            );
          }
          break;
        }
        case "match.removed":
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
          break;
        case "notification.created":
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
          break;
      }
    };

    const connect = async () => {
      if (disposed || socketRef.current) {
        return;
      }
      let url: string;
      try {
        url = await realtimeUrl();
      } catch {
        schedule();
        return;
      }
      if (disposed) return;
      const ws = new WebSocket(url);
      socketRef.current = ws;
      ws.onopen = () => {
        retry = 0;
        setConnected(true);
        // Resync anything missed while offline.
        void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
        void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
      };
      ws.onmessage = (e) => {
        try {
          handle(JSON.parse(String(e.data)) as ServerEvent);
        } catch {
          // Ignore malformed frames.
        }
      };
      ws.onclose = () => {
        socketRef.current = null;
        setConnected(false);
        schedule();
      };
      ws.onerror = () => ws.close();
    };

    const schedule = () => {
      if (disposed) return;
      const delay = Math.min(30_000, 1000 * 2 ** retry);
      retry += 1;
      timer = setTimeout(() => void connect(), delay);
    };

    void connect();
    const sub = AppState.addEventListener("change", (state) => {
      if (state === "active" && !socketRef.current) {
        if (timer) clearTimeout(timer);
        retry = 0;
        void connect();
      }
    });

    return () => {
      disposed = true;
      sub.remove();
      if (timer) clearTimeout(timer);
      socketRef.current?.close();
      socketRef.current = null;
      setConnected(false);
    };
  }, [queryClient, status, user]);

  return <RealtimeContext.Provider value={{ connected }}>{children}</RealtimeContext.Provider>;
}

export function useRealtime(): RealtimeContextValue {
  return useContext(RealtimeContext);
}
