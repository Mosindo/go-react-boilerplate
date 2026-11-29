import { QueryClient } from "@tanstack/react-query";
import { ApiError } from "./client";

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      gcTime: 5 * 60_000,
      refetchOnWindowFocus: false,
      retry: (failureCount, error) => {
        // Client errors (403/404/422...) will not fix themselves.
        if (error instanceof ApiError && error.status < 500 && error.status !== 429) return false;
        return failureCount < 2;
      }
    },
    mutations: { retry: 0 }
  }
});

export const queryKeys = {
  myProfile: ["me", "profile"] as const,
  interests: ["interests"] as const,
  discover: ["discover"] as const,
  likes: ["likes", "received"] as const,
  matches: ["matches"] as const,
  match: (id: string) => ["match", id] as const,
  messages: (conversationId: string) => ["messages", conversationId] as const,
  profile: (userId: string) => ["profile", userId] as const,
  notifications: ["notifications"] as const,
  blocks: ["blocks"] as const
};
