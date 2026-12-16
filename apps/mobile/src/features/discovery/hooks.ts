import { useCallback, useEffect, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { errorMessage, isApiError } from "../../api/client";
import { discoveryApi } from "../../api/endpoints";
import type { MatchSummary, ProfileCard, SwipeAction } from "../../api/types";
import { queryClient, queryKeys } from "../../state/queryClient";
import { showToast } from "../../ui";

const BATCH = 10;

/**
 * Discovery queue: swiped profiles are hidden optimistically, and the next
 * batch is fetched before the stack runs out. The server never returns
 * already-swiped profiles, so no client-side pagination cursor is needed.
 */
export function useDiscoveryDeck() {
  const feed = useQuery({ queryKey: queryKeys.discovery, queryFn: () => discoveryApi.feed(BATCH) });
  const [hidden, setHidden] = useState<Set<string>>(() => new Set());
  const [match, setMatch] = useState<MatchSummary | null>(null);

  const profiles = useMemo(() => (feed.data ?? []).filter((p) => !hidden.has(p.userId)), [feed.data, hidden]);

  useEffect(() => {
    if (feed.data && feed.data.length >= BATCH && profiles.length <= 2 && !feed.isFetching) {
      void feed.refetch();
    }
  }, [feed, profiles.length]);

  const swipe = useCallback(async (profile: ProfileCard, action: SwipeAction) => {
    setHidden((prev) => new Set(prev).add(profile.userId));
    try {
      const result = await discoveryApi.swipe(profile.userId, action);
      if (result.matched && result.match && !result.alreadySwiped) {
        setMatch(result.match);
        void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
      }
    } catch (e) {
      if (isApiError(e, "not_found")) {
        return; // Profile no longer available: keep it hidden.
      }
      setHidden((prev) => {
        const nextSet = new Set(prev);
        nextSet.delete(profile.userId);
        return nextSet;
      });
      showToast(errorMessage(e), "error");
    }
  }, []);

  const reload = useCallback(async () => {
    setHidden(new Set());
    await feed.refetch();
  }, [feed]);

  return { feed, profiles, swipe, match, clearMatch: () => setMatch(null), reload };
}
