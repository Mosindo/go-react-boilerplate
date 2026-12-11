import { useEffect } from "react";
import type { AppNotification, MatchSummary, Message } from "../api/types";
import { appendMessage, markOwnMessagesRead } from "../features/chat/cache";
import { queryClient, queryKeys } from "../lib/queryClient";
import { showToast } from "../shared/feedback";
import { realtime } from "./client";

/**
 * Keeps React Query caches in sync with server events for the signed-in member.
 * Mounted once inside the authenticated part of the app.
 */
export function RealtimeBridge({ currentUserId }: { currentUserId: string }) {
  useEffect(() => {
    realtime.start();
    const unsubscribe = realtime.subscribe((event) => {
      switch (event.type) {
        case "ready":
          void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
          break;
        case "message.created": {
          const message = event.data as Message;
          appendMessage(message);
          void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
          break;
        }
        case "message.read": {
          const { matchId, readAt } = event.data as { matchId: string; readAt: string };
          markOwnMessagesRead(matchId, currentUserId, readAt);
          break;
        }
        case "match.created": {
          const match = event.data as MatchSummary;
          void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
          showToast({ title: "Nouveau match ✨", body: `${match.user.firstName} et vous vous plaisez mutuellement.` });
          break;
        }
        case "match.removed": {
          const { matchId } = event.data as { matchId: string };
          queryClient.removeQueries({ queryKey: queryKeys.messages(matchId) });
          void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
          break;
        }
        case "notification.created": {
          const notification = event.data as AppNotification;
          void queryClient.invalidateQueries({ queryKey: queryKeys.notifications });
          if (notification.type === "message") {
            showToast({ title: notification.title, body: notification.body });
          }
          break;
        }
        default:
          break;
      }
    });
    return () => {
      unsubscribe();
      realtime.stop();
    };
  }, [currentUserId]);

  return null;
}
