import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { matchesApi } from "../../api/endpoints";
import { queryKeys } from "../../state/queryClient";

const PAGE = 30;

export function useMatches() {
  return useInfiniteQuery({
    queryKey: queryKeys.matches,
    queryFn: ({ pageParam }) => matchesApi.list(pageParam, PAGE),
    initialPageParam: 0,
    getNextPageParam: (last, pages) => (last.length === PAGE ? pages.length * PAGE : undefined)
  });
}

export function useMatch(matchId: string) {
  return useQuery({ queryKey: queryKeys.match(matchId), queryFn: () => matchesApi.get(matchId) });
}

export function useMessages(matchId: string) {
  return useInfiniteQuery({
    queryKey: queryKeys.messages(matchId),
    queryFn: ({ pageParam }) => matchesApi.messages(matchId, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => (last.hasMore ? last.messages[last.messages.length - 1]?.id : undefined),
    staleTime: Infinity // kept fresh by realtime events
  });
}
