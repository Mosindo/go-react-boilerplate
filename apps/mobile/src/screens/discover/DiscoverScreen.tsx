import React, { useCallback, useEffect, useRef, useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import { useFocusEffect, type CompositeScreenProps } from "@react-navigation/native";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { discoveryApi } from "../../api/social";
import { errorMessage, isApiError } from "../../api/errors";
import type { ProfileCard, SwipeDirection, SwipeResult } from "../../api/types";
import { keys } from "../../hooks/queries";
import type { MainStackParamList, TabParamList } from "../../navigation/types";
import { spacing, useTheme } from "../../theme";
import { EmptyState, ErrorState, Header, IconButton, Loading, Screen, showToast } from "../../ui";
import { MatchModal } from "./MatchModal";
import { SwipeCard, type SwipeCardHandle } from "./SwipeCard";

type Props = CompositeScreenProps<
  BottomTabScreenProps<TabParamList, "Discover">,
  NativeStackScreenProps<MainStackParamList>
>;

export default function DiscoverScreen({ navigation }: Props) {
  const { colors } = useTheme();
  const client = useQueryClient();
  const feed = useQuery({ queryKey: keys.discovery, queryFn: () => discoveryApi.feed(10), staleTime: 0 });
  const [queue, setQueue] = useState<ProfileCard[]>([]);
  const handled = useRef(new Set<string>());
  const topCard = useRef<SwipeCardHandle>(null);
  const [match, setMatch] = useState<SwipeResult["match"] | null>(null);

  // Merge each fetched batch into the local queue, skipping handled profiles.
  useEffect(() => {
    if (!feed.data) return;
    setQueue((current) => {
      const known = new Set(current.map((c) => c.userId));
      const fresh = feed.data.filter((c) => !known.has(c.userId) && !handled.current.has(c.userId));
      return [...current, ...fresh];
    });
  }, [feed.data]);

  // Coming back to an empty deck looks for new people.
  const isEmpty = queue.length === 0;
  useFocusEffect(
    useCallback(() => {
      if (isEmpty) void feed.refetch();
      // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [isEmpty])
  );

  const onSwiped = async (card: ProfileCard, direction: SwipeDirection) => {
    handled.current.add(card.userId);
    setQueue((q) => {
      const next = q.filter((c) => c.userId !== card.userId);
      if (next.length <= 2 && !feed.isFetching) {
        void client.invalidateQueries({ queryKey: keys.discovery });
      }
      return next;
    });
    try {
      const result = await discoveryApi.swipe(card.userId, direction);
      if (result.matched && result.match) {
        setMatch(result.match);
        void client.invalidateQueries({ queryKey: keys.matches });
      }
    } catch (e) {
      if (!isApiError(e, "already_swiped") && !isApiError(e, "profile_not_found")) {
        showToast(errorMessage(e), "error");
      }
    }
  };

  const header = (
    <Header
      large
      title="Découvrir"
      right={
        <IconButton
          icon="options-outline"
          label="Préférences de recherche"
          background={colors.surfaceMuted}
          onPress={() => navigation.navigate("Preferences")}
        />
      }
    />
  );

  let body: React.ReactNode;
  if (feed.isPending && queue.length === 0) {
    body = <Loading label="Recherche de profils…" />;
  } else if (feed.isError && queue.length === 0) {
    body = <ErrorState message={errorMessage(feed.error)} onRetry={() => feed.refetch()} />;
  } else if (queue.length === 0) {
    body = feed.isFetching ? (
      <Loading />
    ) : (
      <EmptyState
        testID="discover-empty"
        icon="moon-outline"
        title="Personne de nouveau pour l'instant"
        body="Revenez un peu plus tard, ou élargissez votre distance et votre tranche d'âge."
        actionLabel="Modifier mes préférences"
        onAction={() => navigation.navigate("Preferences")}
      />
    );
  } else {
    const visible = queue.slice(0, 2).reverse();
    const current = queue[0];
    body = (
      <>
        <View style={styles.deck}>
          {visible.map((card) => {
            const isTop = card.userId === current.userId;
            return (
              <SwipeCard
                key={card.userId}
                ref={isTop ? topCard : undefined}
                card={card}
                active={isTop}
                onSwiped={(d) => onSwiped(card, d)}
                onOpen={() => navigation.navigate("ProfileDetail", { userId: card.userId })}
              />
            );
          })}
        </View>
        <View style={styles.actions}>
          <IconButton
            icon="close"
            label={`Passer ${current.firstName}`}
            testID="swipe-pass"
            size={64}
            raised
            color={colors.pass}
            background={colors.surface}
            onPress={() => topCard.current?.swipe("pass")}
          />
          <IconButton
            icon="heart"
            label={`Aimer ${current.firstName}`}
            testID="swipe-like"
            size={76}
            raised
            color={colors.onPrimary}
            background={colors.like}
            onPress={() => topCard.current?.swipe("like")}
          />
        </View>
      </>
    );
  }

  return (
    <Screen header={header} testID="discover-screen">
      {body}
      <MatchModal
        match={match}
        onClose={() => setMatch(null)}
        onMessage={(matchId) => {
          setMatch(null);
          navigation.navigate("Chat", { matchId });
        }}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  deck: { flex: 1, marginTop: spacing.xs },
  actions: {
    flexDirection: "row",
    justifyContent: "center",
    alignItems: "center",
    gap: spacing.xxl,
    paddingVertical: spacing.lg
  }
});
