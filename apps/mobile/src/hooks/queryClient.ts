import { QueryClient } from "@tanstack/react-query";
import { ApiError } from "../api/client";

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      gcTime: 10 * 60_000,
      refetchOnWindowFocus: false,
      retry: (failureCount, error) => {
        if (error instanceof ApiError && error.status < 500) {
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
  badges: ["badges"] as const,
  ownProfile: ["profile", "own"] as const,
  preferences: ["preferences"] as const,
  interests: ["interests"] as const,
  discovery: ["discovery"] as const,
  publicProfile: (userId: string) => ["profile", "public", userId] as const,
  likes: ["likes"] as const,
  conversations: ["conversations"] as const,
  messages: (conversationId: string) => ["messages", conversationId] as const,
  notifications: ["notifications"] as const,
  blocks: ["blocks"] as const
};
