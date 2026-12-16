import { QueryClient } from "@tanstack/react-query";
import { ApiError } from "../api/client";

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      gcTime: 10 * 60_000,
      refetchOnWindowFocus: false,
      retry: (failureCount, error) => {
        // Never retry client errors (validation, auth, not found).
        if (error instanceof ApiError && error.status >= 400 && error.status < 500) {
          return false;
        }
        return failureCount < 2;
      }
    },
    mutations: { retry: 0 }
  }
});

export const queryKeys = {
  me: ["me"] as const,
  ownProfile: ["profile", "me"] as const,
  interests: ["interests"] as const,
  discovery: ["discovery"] as const,
  card: (userId: string) => ["profile", "card", userId] as const,
  matches: ["matches"] as const,
  match: (matchId: string) => ["matches", matchId] as const,
  messages: (matchId: string) => ["messages", matchId] as const,
  notifications: ["notifications"] as const,
  unreadNotifications: ["notifications", "unread"] as const,
  blocks: ["blocks"] as const
};
