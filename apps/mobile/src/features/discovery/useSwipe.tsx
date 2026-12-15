import React, { createContext, useCallback, useContext, useState } from "react";
import { useNavigation, type NavigationProp } from "@react-navigation/native";
import { useQueryClient } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../../api/client";
import { matchingApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queries";
import type { ProfileCard, SwipeAction } from "../../api/types";
import { useToast } from "../../components";
import type { MainStackParamList } from "../../navigation/types";
import { MatchModal } from "./MatchModal";

type Celebration = { matchId: string; userId: string; firstName: string; photoUrl?: string } | null;

const SwipeContext = createContext<(card: ProfileCard, action: SwipeAction) => Promise<void>>(async () => undefined);

/**
 * Owns the swipe side effects (API call, deck cache update, match
 * celebration) so the deck and the full profile screen behave the same.
 */
export function SwipeProvider({ children }: { children: React.ReactNode }) {
  const queryClient = useQueryClient();
  const toast = useToast();
  const navigation = useNavigation<NavigationProp<MainStackParamList>>();
  const [celebration, setCelebration] = useState<Celebration>(null);

  const swipe = useCallback(
    async (card: ProfileCard, action: SwipeAction) => {
      // Optimistic: the card leaves the deck immediately.
      queryClient.setQueryData<ProfileCard[]>(queryKeys.discovery, (cards) => cards?.filter((c) => c.userId !== card.userId));
      try {
        const result = await matchingApi.swipe(card.userId, action);
        if (result.matched && result.match) {
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
          setCelebration({
            matchId: result.match.id,
            userId: card.userId,
            firstName: card.firstName,
            photoUrl: card.photos[0]?.url
          });
        }
      } catch (e) {
        // Already answered / no longer available: the card is gone anyway.
        if (e instanceof ApiError && (e.code === "already_swiped" || e.code === "profile_unavailable")) {
          return;
        }
        toast(errorMessage(e), "danger");
        queryClient.setQueryData<ProfileCard[]>(queryKeys.discovery, (cards) => (cards ? [card, ...cards] : [card]));
      }
    },
    [queryClient, toast]
  );

  return (
    <SwipeContext.Provider value={swipe}>
      {children}
      <MatchModal
        visible={celebration !== null}
        firstName={celebration?.firstName ?? ""}
        photoUrl={celebration?.photoUrl}
        onClose={() => setCelebration(null)}
        onMessage={() => {
          if (!celebration) return;
          setCelebration(null);
          navigation.navigate("Chat", {
            matchId: celebration.matchId,
            userId: celebration.userId,
            firstName: celebration.firstName,
            photoUrl: celebration.photoUrl
          });
        }}
      />
    </SwipeContext.Provider>
  );
}

export function useSwipe() {
  return useContext(SwipeContext);
}
