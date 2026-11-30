import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigation } from "@react-navigation/native";
import { discoveryApi } from "../../api/endpoints";
import type { SwipeAction } from "../../api/types";
import { errorMessage } from "../../lib/errors";
import { queryKeys } from "../../lib/queryKeys";
import { useFeedback } from "../../ui";

type SwipedListener = (userId: string) => void;
const swipedListeners = new Set<SwipedListener>();

/** The discovery deck subscribes to drop profiles swiped from other screens. */
export function onProfileSwiped(listener: SwipedListener): () => void {
  swipedListeners.add(listener);
  return () => swipedListeners.delete(listener);
}

/** Sends a like/pass and opens the match screen when it is reciprocal. */
export function useSwipe() {
  const client = useQueryClient();
  const navigation = useNavigation();
  const { toast } = useFeedback();
  return useMutation({
    mutationFn: ({ userId, action }: { userId: string; action: SwipeAction }) => discoveryApi.swipe(userId, action),
    onMutate: ({ userId }) => swipedListeners.forEach((l) => l(userId)),
    onSuccess: (res) => {
      void client.invalidateQueries({ queryKey: queryKeys.likes });
      if (res.matched && res.match) {
        void client.invalidateQueries({ queryKey: queryKeys.conversations });
        navigation.navigate("Match", { match: res.match });
      }
    },
    onError: (err) => toast(errorMessage(err, "Action non enregistrée, réessayez."), "danger")
  });
}
