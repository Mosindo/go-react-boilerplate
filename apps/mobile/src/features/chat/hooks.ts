import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { fetchConversations, fetchMessages } from "../../api/chat";
import { fetchBadges } from "../../api/notifications";
import { queryKeys } from "../../api/queryKeys";
import { useRealtime } from "../../realtime/RealtimeProvider";

/** Polls only while the realtime socket is down (fallback sync). */
function useFallbackInterval(ms: number): number | false {
  const { connected } = useRealtime();
  return connected ? false : ms;
}

export function useConversations() {
  const refetchInterval = useFallbackInterval(20_000);
  return useInfiniteQuery({
    queryKey: queryKeys.conversations,
    queryFn: ({ pageParam }) => fetchConversations(pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor,
    refetchInterval
  });
}

export function useMessages(conversationId: string) {
  const refetchInterval = useFallbackInterval(8_000);
  return useInfiniteQuery({
    queryKey: queryKeys.messages(conversationId),
    queryFn: ({ pageParam }) => fetchMessages(conversationId, pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (last) => last.nextCursor,
    refetchInterval,
    // Only the newest page is refetched by polling; older pages are immutable.
    maxPages: 20
  });
}

export function useBadges() {
  const refetchInterval = useFallbackInterval(30_000);
  return useQuery({ queryKey: queryKeys.badges, queryFn: fetchBadges, refetchInterval });
}
