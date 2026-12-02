import { QueryClient } from "@tanstack/react-query";
import { ApiError } from "../api/client";

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      retry: (failures, error) => {
        if (error instanceof ApiError && error.status >= 400 && error.status < 500) return false;
        return failures < 2;
      }
    },
    mutations: { retry: 0 }
  }
});

export const keys = {
  me: ["me"] as const,
  profile: ["profile", "mine"] as const,
  interests: ["interests"] as const,
  publicProfile: (userId: string) => ["profile", "public", userId] as const,
  discovery: ["discovery"] as const,
  likes: ["likes"] as const,
  conversations: ["conversations"] as const,
  conversation: (id: string) => ["conversation", id] as const,
  messages: (id: string) => ["messages", id] as const,
  notifications: ["notifications"] as const,
  badges: ["badges"] as const,
  blocks: ["blocks"] as const
};
