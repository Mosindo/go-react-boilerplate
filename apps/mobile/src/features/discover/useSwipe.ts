import { useNavigation } from "@react-navigation/native";
import { useMutation, useQueryClient, type InfiniteData } from "@tanstack/react-query";
import * as Haptics from "expo-haptics";
import { Platform } from "react-native";
import { ApiError, errorMessage } from "../../api/client";
import { discoveryApi } from "../../api/lueur";
import type { Paginated, PublicProfile, ReceivedLike, SwipeAction } from "../../api/types";
import { rememberLocalMatch } from "../../state/localMatches";
import { keys } from "../../state/queryClient";
import { showToast } from "../../ui";

/** Profiles answered during this session; keeps them out of the deck while requests settle. */
export const answeredIds = new Set<string>();

type Variables = { profile: PublicProfile; action: SwipeAction };

export function useSwipe() {
  const qc = useQueryClient();
  const navigation = useNavigation();

  return useMutation({
    mutationFn: ({ profile, action }: Variables) => discoveryApi.swipe(profile.userId, action),
    onMutate: ({ profile, action }) => {
      answeredIds.add(profile.userId);
      if (action === "like" && Platform.OS !== "web") void Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Light);
      qc.setQueryData<PublicProfile[]>(keys.discovery, (list) => list?.filter((p) => p.userId !== profile.userId));
      qc.setQueryData<InfiniteData<Paginated<"likes", ReceivedLike>>>(keys.likes, (data) =>
        data ? { ...data, pages: data.pages.map((p) => ({ ...p, likes: p.likes.filter((l) => l.profile.userId !== profile.userId) })) } : data
      );
    },
    onSuccess: (result, { profile }) => {
      void qc.invalidateQueries({ queryKey: keys.badges });
      if (result.matched && result.match) {
        rememberLocalMatch(result.match.conversationId);
        if (Platform.OS !== "web") void Haptics.notificationAsync(Haptics.NotificationFeedbackType.Success);
        void qc.invalidateQueries({ queryKey: keys.conversations });
        navigation.navigate("Match", { conversationId: result.match.conversationId, profile: result.profile ?? profile });
      }
    },
    onError: (error) => {
      if (error instanceof ApiError && (error.code === "already_swiped" || error.code === "profile_not_found")) return;
      showToast(errorMessage(error), "error");
      void qc.invalidateQueries({ queryKey: keys.discovery });
    }
  });
}
