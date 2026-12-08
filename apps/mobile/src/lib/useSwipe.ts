import { useCallback } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../api/client";
import { queryKeys } from "../api/queryKeys";
import { discoveryApi } from "../api/social";
import type { SwipeAction } from "../api/types";
import { useRealtime } from "../realtime/RealtimeProvider";
import { toast } from "../ui";
import { markHandled } from "./handledProfiles";

/** Records a like/pass, hides the profile and celebrates a mutual like. */
export function useSwipe() {
  const queryClient = useQueryClient();
  const { showMatch } = useRealtime();
  return useCallback(
    async (userId: string, action: SwipeAction) => {
      markHandled(userId);
      try {
        const result = await discoveryApi.swipe(userId, action);
        if (result.matched && result.match) {
          showMatch(result.match);
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
        }
      } catch (e) {
        if (!(e instanceof ApiError && (e.code === "already_swiped" || e.code === "profile_not_found"))) {
          toast(errorMessage(e), "error");
        }
      }
    },
    [queryClient, showMatch]
  );
}
