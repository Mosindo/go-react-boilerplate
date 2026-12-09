import { QueryClient } from "@tanstack/react-query";
import { ApiError } from "../api/client";

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      retry: (count, error) => {
        if (error instanceof ApiError && error.status >= 400 && error.status < 500) {
          return false;
        }
        return count < 2;
      }
    },
    mutations: { retry: 0 }
  }
});

export const queryKeys = {
  ownProfile: ["profile", "own"] as const,
  interests: ["interests"] as const,
  discovery: ["discovery"] as const,
  publicProfile: (userId: string) => ["profile", "public", userId] as const,
  conversations: ["conversations"] as const,
  conversation: (id: string) => ["conversations", id] as const,
  messages: (id: string) => ["messages", id] as const,
  notifications: ["notifications"] as const,
  blocks: ["blocks"] as const
};
