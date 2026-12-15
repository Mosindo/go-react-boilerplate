import { useQuery } from "@tanstack/react-query";
import { ApiError } from "./client";
import { notificationsApi, profileApi } from "./endpoints";
import type { OwnProfile } from "./types";

export const queryKeys = {
  myProfile: ["profile", "me"] as const,
  interests: ["interests"] as const,
  discovery: ["discovery"] as const,
  matches: ["matches"] as const,
  messages: (matchId: string) => ["messages", matchId] as const,
  card: (userId: string) => ["card", userId] as const,
  notifications: ["notifications"] as const,
  blocked: ["blocked"] as const
};

/** The signed-in user's profile, or null while it has not been created. */
export function useMyProfile() {
  return useQuery<OwnProfile | null, Error>({
    queryKey: queryKeys.myProfile,
    queryFn: async () => {
      try {
        return await profileApi.mine();
      } catch (error) {
        if (error instanceof ApiError && error.status === 404) {
          return null;
        }
        throw error;
      }
    }
  });
}

export function useInterests() {
  return useQuery({ queryKey: queryKeys.interests, queryFn: profileApi.interests, staleTime: 60 * 60_000 });
}

export function useUnreadNotifications(enabled: boolean) {
  return useQuery({
    queryKey: queryKeys.notifications,
    queryFn: () => notificationsApi.list(),
    enabled,
    select: (page) => page.unreadCount
  });
}
