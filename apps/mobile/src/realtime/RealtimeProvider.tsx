import React, { createContext, useContext, useEffect, useState } from "react";
import { AppState } from "react-native";
import type { InfiniteData } from "@tanstack/react-query";
import { refreshSession } from "../api/client";
import { websocketUrl } from "../api/config";
import { queryKeys } from "../api/queryKeys";
import { currentTokens, onTokensChange } from "../api/tokens";
import type { AppNotification, MatchCreated, Message, MessagesPage } from "../api/types";
import { queryClient, useAuth } from "../auth/AuthProvider";
import { showToast } from "../ui/toast";

type RealtimeEvent =
  | { type: "ready" }
  | { type: "message.created"; data: Message }
  | { type: "match.read"; data: { matchId: string; readAt: string } }
  | { type: "match.read.self"; data: { matchId: string; readAt: string } }
  | { type: "match.created"; data: MatchCreated }
  | { type: "match.removed"; data: { matchId: string } }
  | { type: "notification.created"; data: AppNotification };

const ConnectedContext = createContext(false);

/** True while the WebSocket is authenticated; screens poll as a fallback otherwise. */
export function useRealtimeConnected(): boolean {
  return useContext(ConnectedContext);
}

let activeChatId: string | null = null;

/** Lets the open chat screen suppress "new message" toasts for itself. */
export function setActiveChat(matchId: string | null) {
  activeChatId = matchId;
}

function appendMessage(message: Message) {
  queryClient.setQueryData<InfiniteData<MessagesPage, string | undefined>>(
    queryKeys.messages(message.matchId),
    (data) => {
      if (!data || data.pages.length === 0) {
        return data;
      }
      const [newest, ...older] = data.pages;
      if (newest.messages.some((m) => m.id === message.id)) {
        return data;
      }
      return { ...data, pages: [{ ...newest, messages: [...newest.messages, message] }, ...older] };
    }
  );
}

function setOtherRead(matchId: string, readAt: string) {
  queryClient.setQueryData<InfiniteData<MessagesPage, string | undefined>>(queryKeys.messages(matchId), (data) => {
    if (!data || data.pages.length === 0) {
      return data;
    }
    const [newest, ...older] = data.pages;
    return { ...data, pages: [{ ...newest, otherLastReadAt: readAt }, ...older] };
  });
}

function handle(event: RealtimeEvent, myId: string | undefined) {
  switch (event.type) {
    case "message.created":
      appendMessage(event.data);
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      void queryClient.invalidateQueries({ queryKey: queryKeys.unreadMessages });
      if (event.data.senderId !== myId && activeChatId !== event.data.matchId) {
        showToast("Nouveau message reçu");
      }
      break;
    case "match.read":
      setOtherRead(event.data.matchId, event.data.readAt);
      break;
    case "match.read.self":
      void queryClient.invalidateQueries({ queryKey: queryKeys.unreadMessages });
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      break;
    case "match.created":
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      void queryClient.invalidateQueries({ queryKey: queryKeys.likes });
      showToast(`Nouveau match avec ${event.data.user.firstName} !`, "success");
      break;
    case "match.removed":
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      void queryClient.invalidateQueries({ queryKey: queryKeys.unreadMessages });
      queryClient.removeQueries({ queryKey: queryKeys.messages(event.data.matchId) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.match(event.data.matchId) });
      break;
    case "notification.created":
      void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
      void queryClient.invalidateQueries({ queryKey: queryKeys.unreadNotifications });
      void queryClient.invalidateQueries({ queryKey: queryKeys.likes });
      break;
    default:
      break;
  }
}

export function RealtimeProvider({ myId, children }: { myId: string | undefined; children: React.ReactNode }) {
  const { status } = useAuth();
  const [connected, setConnected] = useState(false);

  useEffect(() => {
    if (status !== "signedIn") {
      return;
    }
    let socket: WebSocket | null = null;
    let retry = 0;
    let timer: ReturnType<typeof setTimeout> | null = null;
    let stopped = false;

    const schedule = () => {
      if (stopped) {
        return;
      }
      const delay = Math.min(30_000, 1000 * 2 ** retry);
      retry += 1;
      timer = setTimeout(connect, delay);
    };

    function connect() {
      const tokens = currentTokens();
      if (stopped || !tokens) {
        return;
      }
      const ws = new WebSocket(websocketUrl());
      socket = ws;
      ws.onopen = () => ws.send(JSON.stringify({ type: "auth", token: tokens.accessToken }));
      ws.onmessage = (msg) => {
        let event: RealtimeEvent;
        try {
          event = JSON.parse(String(msg.data)) as RealtimeEvent;
        } catch {
          return;
        }
        if (event.type === "ready") {
          retry = 0;
          setConnected(true);
          // Catch up on anything missed while disconnected.
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          void queryClient.invalidateQueries({ queryKey: queryKeys.unreadMessages });
          void queryClient.invalidateQueries({ queryKey: queryKeys.unreadNotifications });
          void queryClient.invalidateQueries({ queryKey: ["messages"] });
          void queryClient.invalidateQueries({ queryKey: ["match"] });
          return;
        }
        handle(event, myId);
      };
      ws.onclose = (e) => {
        setConnected(false);
        if (socket !== ws || stopped) {
          return;
        }
        if (e.code === 4401) {
          // Access token expired or session ended: refresh then reconnect.
          void refreshSession().then((ok) => (ok ? schedule() : undefined));
          return;
        }
        schedule();
      };
      ws.onerror = () => ws.close();
    }

    connect();
    const appState = AppState.addEventListener("change", (next) => {
      if (next === "active" && (!socket || socket.readyState === WebSocket.CLOSED)) {
        retry = 0;
        if (timer) {
          clearTimeout(timer);
        }
        connect();
      }
    });
    const unsubscribe = onTokensChange((tokens) => {
      if (!tokens) {
        socket?.close();
      }
    });

    return () => {
      stopped = true;
      if (timer) {
        clearTimeout(timer);
      }
      appState.remove();
      unsubscribe();
      socket?.close();
      setConnected(false);
    };
  }, [status, myId]);

  return <ConnectedContext.Provider value={connected}>{children}</ConnectedContext.Provider>;
}
