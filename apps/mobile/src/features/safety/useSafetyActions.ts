import { useMutation, useQueryClient } from "@tanstack/react-query";
import { queryKeys } from "../../api/queryKeys";
import { hideConversation, unmatch } from "../../api/matches";
import { blockUser, reportUser } from "../../api/safety";
import type { ReportReason } from "../../api/types";
import { removeMatchFromCache } from "../../realtime/cache";

/** Shared mutations for block / report / unmatch / hide, keeping caches consistent. */
export function useSafetyActions() {
  const queryClient = useQueryClient();

  const afterUserRemoved = (userId: string) => {
    const matches = queryClient.getQueryData<{ id: string; user: { userId: string } }[]>(queryKeys.matches);
    matches?.filter((match) => match.user.userId === userId).forEach((match) => removeMatchFromCache(queryClient, match.id));
    queryClient.removeQueries({ queryKey: queryKeys.publicProfile(userId) });
    void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
    void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
  };

  const block = useMutation({
    mutationFn: (userId: string) => blockUser(userId),
    onSuccess: (_result, userId) => afterUserRemoved(userId)
  });

  const report = useMutation({
    mutationFn: (input: { userId: string; reason: ReportReason; details?: string }) =>
      reportUser(input.userId, input.reason, input.details),
    onSuccess: (_result, input) => afterUserRemoved(input.userId)
  });

  const unmatchMutation = useMutation({
    mutationFn: (matchId: string) => unmatch(matchId),
    onSuccess: (_result, matchId) => {
      removeMatchFromCache(queryClient, matchId);
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    }
  });

  const hide = useMutation({
    mutationFn: (matchId: string) => hideConversation(matchId),
    onSuccess: (_result, matchId) => {
      removeMatchFromCache(queryClient, matchId);
      void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    }
  });

  return { block, report, unmatch: unmatchMutation, hide };
}
