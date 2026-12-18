import React, { useEffect, useMemo, useRef } from "react";
import { StyleSheet, View } from "react-native";
import type { SwipeAction } from "../../api/types";
import { useMyProfile } from "../../hooks/queries";
import type { TabScreenProps } from "../../navigation/types";
import { useRealtime } from "../../realtime/RealtimeProvider";
import { showToast } from "../../shared/feedback";
import { EmptyState, ErrorState, IconButton, LoadingState, Screen, Text, colors, layout, spacing } from "../../shared/ui";
import { decide, refill, useDeck } from "./deckStore";
import { SwipeCard, type SwipeCardHandle } from "./SwipeCard";

export default function DiscoverScreen({ navigation }: TabScreenProps<"Discover">) {
  const deck = useDeck();
  const { data: me } = useMyProfile();
  const { showMatch } = useRealtime();
  const cardRef = useRef<SwipeCardHandle>(null);
  const sharedIds = useMemo(() => new Set(me?.interests.map((i) => i.id) ?? []), [me?.interests]);

  useEffect(() => {
    if (deck.queue.length === 0) void refill(true);
    // Only on mount: later refills are driven by decisions.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const top = deck.queue[0];

  async function onDecision(userId: string, action: SwipeAction) {
    try {
      const match = await decide(userId, action);
      if (match) showMatch(match);
    } catch (err) {
      showToast(err instanceof Error ? err.message : "Action impossible.", "danger");
    }
  }

  let body: React.ReactNode;
  if (!top && deck.loading) {
    body = <LoadingState label="Recherche de profils…" />;
  } else if (!top && deck.error) {
    body = <ErrorState message={deck.error} onRetry={() => void refill(true)} />;
  } else if (!top) {
    body = (
      <EmptyState
        actionLabel="Élargir mes critères"
        icon="sparkles-outline"
        message="Vous avez vu tous les profils correspondant à vos critères. Revenez plus tard ou élargissez vos préférences."
        onAction={() => navigation.navigate("Preferences")}
        testID="discover-empty"
        title="Plus personne pour l'instant"
      />
    );
  } else {
    body = (
      <>
        <View style={styles.deck}>
          {deck.queue[1] ? <View style={styles.nextCard} /> : null}
          <SwipeCard
            key={top.userId}
            onDecision={(a) => void onDecision(top.userId, a)}
            profile={top}
            ref={cardRef}
            sharedInterestIds={sharedIds}
          />
        </View>
        <View style={styles.actions}>
          <IconButton
            accessibilityLabel={`Passer le profil de ${top.firstName}`}
            background={colors.surfaceMuted}
            color={colors.textMuted}
            icon="close"
            onPress={() => cardRef.current?.swipe("pass")}
            size={30}
            testID="discover-pass"
          />
          <IconButton
            accessibilityLabel={`Voir le profil complet de ${top.firstName}`}
            background={colors.surface}
            color={colors.sage}
            icon="information-circle-outline"
            onPress={() => navigation.navigate("ProfileDetail", { userId: top.userId, fromDiscovery: true })}
            size={22}
            testID="discover-info"
          />
          <IconButton
            accessibilityLabel={`Aimer le profil de ${top.firstName}`}
            background={colors.primary}
            color={colors.onPrimary}
            icon="heart"
            onPress={() => cardRef.current?.swipe("like")}
            size={30}
            testID="discover-like"
          />
        </View>
      </>
    );
  }

  return (
    <Screen testID="discover-screen">
      <View style={styles.header}>
        <Text variant="title">Découvrir</Text>
      </View>
      <View style={styles.body}>{body}</View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: {
    paddingHorizontal: spacing.xl,
    paddingTop: spacing.md,
    paddingBottom: spacing.sm
  },
  body: {
    flex: 1,
    width: "100%",
    maxWidth: layout.maxContentWidth,
    alignSelf: "center",
    paddingHorizontal: spacing.lg,
    paddingBottom: spacing.lg
  },
  deck: {
    flex: 1
  },
  nextCard: {
    ...StyleSheet.absoluteFillObject,
    top: spacing.sm,
    left: spacing.md,
    right: spacing.md,
    borderRadius: 28,
    backgroundColor: colors.surfaceMuted,
    opacity: 0.6
  },
  actions: {
    flexDirection: "row",
    justifyContent: "center",
    alignItems: "center",
    gap: spacing.xl,
    paddingTop: spacing.lg
  }
});
