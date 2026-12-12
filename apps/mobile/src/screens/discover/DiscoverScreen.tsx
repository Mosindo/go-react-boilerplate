import React, { useCallback, useEffect, useRef, useState } from "react";
import { StyleSheet, View } from "react-native";
import { useFocusEffect } from "@react-navigation/native";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { errorMessage, isApiError } from "../../api/client";
import { fetchDiscovery, swipe } from "../../api/discovery";
import { queryKeys } from "../../api/queryKeys";
import type { PublicProfile, SwipeAction } from "../../api/types";
import { SwipeCard, type SwipeCardHandle } from "../../features/discovery/SwipeCard";
import type { TabScreenProps } from "../../navigation/types";
import { useSession } from "../../session/SessionProvider";
import { useTheme } from "../../theme";
import { EmptyState, ErrorState, IconButton, Loading, Screen, Text, showToast } from "../../shared/ui";
import { dedupeBy } from "../../utils/format";

const BATCH_SIZE = 10;
const REFILL_THRESHOLD = 3;

export default function DiscoverScreen({ navigation }: TabScreenProps<"Discover">) {
  const { spacing } = useTheme();
  const queryClient = useQueryClient();
  const { refreshMe } = useSession();
  const [queue, setQueue] = useState<PublicProfile[]>([]);
  const swiped = useRef(new Set<string>());
  const known = useRef(new Set<string>());
  const [exhausted, setExhausted] = useState(false);
  const cardRef = useRef<SwipeCardHandle>(null);

  const discovery = useQuery({
    queryKey: queryKeys.discovery,
    queryFn: () => fetchDiscovery(BATCH_SIZE),
    staleTime: 0,
    retry: (count, error) => !isApiError(error, "profile_incomplete") && count < 2
  });

  // Merge each fetched batch into the local queue, skipping anything already swiped or queued.
  useEffect(() => {
    if (!discovery.data) {
      return;
    }
    const fresh = discovery.data.filter((profile) => !known.current.has(profile.userId) && !swiped.current.has(profile.userId));
    fresh.forEach((profile) => known.current.add(profile.userId));
    setExhausted(fresh.length === 0);
    setQueue((current) =>
      dedupeBy(
        [...current, ...discovery.data.filter((profile) => !swiped.current.has(profile.userId))],
        (profile) => profile.userId
      )
    );
  }, [discovery.data, discovery.dataUpdatedAt]);

  useEffect(() => {
    if (isApiError(discovery.error, "profile_incomplete")) {
      void refreshMe();
    }
  }, [discovery.error, refreshMe]);

  const { refetch, isFetching } = discovery;
  useEffect(() => {
    if (queue.length <= REFILL_THRESHOLD && !isFetching && discovery.isSuccess && !exhausted) {
      void refetch();
    }
  }, [discovery.isSuccess, exhausted, isFetching, queue.length, refetch]);

  const checkAgain = useCallback(() => {
    setExhausted(false);
    void refetch();
  }, [refetch]);

  // New people may have joined since the deck ran out: look again when the tab regains focus.
  useFocusEffect(
    useCallback(() => {
      if (exhausted && queue.length === 0) {
        checkAgain();
      }
    }, [checkAgain, exhausted, queue.length])
  );

  const swipeMutation = useMutation({
    mutationFn: ({ profile, action }: { profile: PublicProfile; action: SwipeAction }) => swipe(profile.userId, action),
    onSuccess: (result) => {
      if (result.matched && result.match) {
        void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
        navigation.navigate("MatchCelebration", { match: result.match });
      }
    },
    onError: (error) => {
      if (!isApiError(error, "already_swiped") && !isApiError(error, "profile_not_found")) {
        showToast({ title: "That didn't go through", body: errorMessage(error), tone: "error" });
      }
    }
  });

  const handleSwiped = useCallback(
    (profile: PublicProfile, action: SwipeAction) => {
      swiped.current.add(profile.userId);
      setQueue((current) => current.filter((item) => item.userId !== profile.userId));
      swipeMutation.mutate({ profile, action });
    },
    [swipeMutation]
  );

  const top = queue[0];
  const nextUp = queue[1];

  let body: React.ReactNode;
  if (discovery.isPending && queue.length === 0) {
    body = <Loading label="Finding people for you…" />;
  } else if (discovery.isError && queue.length === 0 && !isApiError(discovery.error, "profile_incomplete")) {
    body = <ErrorState message={errorMessage(discovery.error)} onRetry={() => void refetch()} />;
  } else if (!top) {
    // Until a batch comes back with nobody new, an empty queue just means "refilling".
    body = isFetching || !exhausted ? (
      <Loading label="Looking for more people…" />
    ) : (
      <EmptyState
        testID="discover-empty"
        glyph="◌"
        title="You've seen everyone for now"
        message="Widen your age range or distance to meet more people. New members join every day."
        actionLabel="Check again"
        onAction={checkAgain}
        secondaryActionLabel="Adjust preferences"
        onSecondaryAction={() => navigation.navigate("Preferences")}
      />
    );
  } else {
    body = (
      <>
        <View style={styles.deck}>
          {nextUp ? (
            <View style={[StyleSheet.absoluteFillObject, styles.behind]} pointerEvents="none">
              <SwipeCard key={`behind-${nextUp.userId}`} testID="discover-card-next" profile={nextUp} onSwiped={() => undefined} onOpen={() => undefined} />
            </View>
          ) : null}
          <SwipeCard
            key={top.userId}
            ref={cardRef}
            profile={top}
            onSwiped={(action) => handleSwiped(top, action)}
            onOpen={() => navigation.navigate("ProfileDetail", { userId: top.userId, fromDiscovery: true })}
          />
        </View>
        <View style={[styles.actions, { paddingVertical: spacing.lg, gap: spacing.xxl }]}>
          <IconButton
            glyph="✕"
            size={64}
            tone="pass"
            accessibilityLabel={`Pass on ${top.firstName}`}
            onPress={() => cardRef.current?.swipe("pass")}
            testID="discover-pass-button"
          />
          <IconButton
            glyph="♥"
            size={72}
            tone="accent"
            accessibilityLabel={`Like ${top.firstName}`}
            onPress={() => cardRef.current?.swipe("like")}
            testID="discover-like-button"
          />
        </View>
      </>
    );
  }

  return (
    <Screen testID="discover-screen" contentStyle={{ paddingBottom: 0 }}>
      <View style={[styles.header, { paddingVertical: spacing.sm }]}>
        <Text variant="title">Discover</Text>
        <IconButton glyph="☰" accessibilityLabel="Discovery preferences" onPress={() => navigation.navigate("Preferences")} />
      </View>
      {body}
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between" },
  deck: { flex: 1, marginTop: 8 },
  behind: { transform: [{ scale: 0.96 }, { translateY: 10 }], opacity: 0.9 },
  actions: { flexDirection: "row", justifyContent: "center", alignItems: "center" }
});
