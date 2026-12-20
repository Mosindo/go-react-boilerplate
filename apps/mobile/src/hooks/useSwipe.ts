import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../api/client";
import { swipe } from "../api/discovery";
import type { SwipeAction } from "../api/types";
import { showToast } from "../ui";
import { queryKeys } from "./queryClient";
import { useMatchModal } from "./useMatchModal";

type Listener = (userId: string) => void;
const listeners = new Set<Listener>();

/** Lets the discovery deck drop profiles that were swiped from another screen. */
export function subscribeSwiped(listener: Listener): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function notifySwiped(userId: string) {
  listeners.forEach((listener) => listener(userId));
}

/** Swipe mutation for screens other than the deck (profile detail, likes list). */
export function useSwipeMutation(onDone?: (action: SwipeAction) => void) {
  const client = useQueryClient();
  const { showMatch } = useMatchModal();
  return useMutation({
    mutationFn: ({ userId, action }: { userId: string; action: SwipeAction }) => swipe(userId, action),
    onSuccess: (result, { userId, action }) => {
      notifySwiped(userId);
      if (result.matched && result.conversation) {
        showMatch(result.conversation);
      }
      void client.invalidateQueries({ queryKey: queryKeys.likes });
      void client.invalidateQueries({ queryKey: queryKeys.badges });
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
      onDone?.(action);
    },
    onError: (error, { userId, action }) => {
      if (error instanceof ApiError && error.status === 409) {
        notifySwiped(userId);
        onDone?.(action);
        return;
      }
      showToast(errorMessage(error), "error");
    }
  });
}
