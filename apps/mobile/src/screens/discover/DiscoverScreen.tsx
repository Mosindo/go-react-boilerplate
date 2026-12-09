import React, { useCallback, useEffect, useRef, useState } from "react";
import { StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { useFocusEffect } from "@react-navigation/native";
import { ApiError, errorMessage } from "../../api/client";
import { mediaUrl } from "../../api/config";
import { discoveryApi } from "../../api/endpoints";
import type { MatchInfo, PublicProfile } from "../../api/types";
import { mergeUnique } from "../../lib/collections";
import { useAppNavigation } from "../../navigation/hooks";
import { useOwnProfile } from "../../state/hooks";
import { queryClient, queryKeys } from "../../state/queryClient";
import { spacing, useTheme } from "../../theme";
import { EmptyState, ErrorState, IconButton, LoadingState, Photo, Screen, Text, showToast } from "../../ui";
import { MatchModal } from "./MatchModal";
import { SwipeCard, type SwipeCardHandle, type SwipeDirection } from "./SwipeCard";

const REFILL_THRESHOLD = 3;

export default function DiscoverScreen() {
  const navigation = useAppNavigation();
  const { colors } = useTheme();
  const own = useOwnProfile();
  const [deck, setDeck] = useState<PublicProfile[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [exhausted, setExhausted] = useState(false);
  const [match, setMatch] = useState<MatchInfo | null>(null);
  const seen = useRef(new Set<string>());
  const fetching = useRef(false);
  const topCard = useRef<SwipeCardHandle>(null);

  const load = useCallback(async (reset = false) => {
    if (fetching.current) {
      return;
    }
    fetching.current = true;
    setLoading(true);
    setError(null);
    try {
      const batch = await discoveryApi.next(10);
      setDeck((current) => mergeUnique(reset ? [] : current, batch, (p) => p.userId, seen.current));
      setExhausted(batch.length === 0);
      // Warm the image cache for the first photos of the batch.
      void Image.prefetch(batch.map((p) => mediaUrl(p.photos[0]?.url)).filter((u): u is string => !!u));
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      fetching.current = false;
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load(true);
  }, [load]);

  // Preferences may have changed while away: refresh an empty deck on focus.
  useFocusEffect(
    useCallback(() => {
      if (exhausted) {
        void load(true);
      }
    }, [exhausted, load])
  );

  useEffect(() => {
    if (!loading && !exhausted && !error && deck.length < REFILL_THRESHOLD) {
      void load();
    }
  }, [deck.length, loading, exhausted, error, load]);

  const decide = useCallback(async (profile: PublicProfile, direction: SwipeDirection) => {
    seen.current.add(profile.userId);
    setDeck((current) => current.filter((p) => p.userId !== profile.userId));
    try {
      if (direction === "pass") {
        await discoveryApi.pass(profile.userId);
        return;
      }
      const result = await discoveryApi.like(profile.userId);
      if (result.matched && result.match) {
        setMatch(result.match);
        void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      }
    } catch (e) {
      // Already answered or no longer available: the card is simply gone.
      if (e instanceof ApiError && (e.status === 409 || e.status === 404)) {
        return;
      }
      showToast(errorMessage(e), "error");
    }
  }, []);

  const top = deck[0];
  const next = deck[1];

  let content: React.ReactNode;
  if (top) {
    content = (
      <View style={styles.stack}>
        {next ? (
          <View pointerEvents="none" style={[styles.behind, { backgroundColor: colors.surfaceAlt }]}>
            <Photo style={StyleSheet.absoluteFill} uri={next.photos[0]?.url} />
          </View>
        ) : null}
        <SwipeCard
          key={top.userId}
          onOpenProfile={() => navigation.navigate("ProfileDetail", { userId: top.userId })}
          onSwiped={(direction) => decide(top, direction)}
          profile={top}
          ref={topCard}
        />
      </View>
    );
  } else if (loading) {
    content = <LoadingState label="Recherche de profils…" />;
  } else if (error) {
    content = <ErrorState message={error} onRetry={() => load(true)} />;
  } else {
    content = (
      <EmptyState
        actionLabel="Ajuster mes préférences"
        icon="compass-outline"
        message="Revenez un peu plus tard ou élargissez la distance et la tranche d’âge pour découvrir plus de monde."
        onAction={() => navigation.navigate("Preferences")}
        testID="discover-empty"
        title="Vous avez fait le tour"
      />
    );
  }

  return (
    <Screen edges={["top", "left", "right"]} testID="discover-screen">
      <View style={styles.header}>
        <Text variant="title">Découvrir</Text>
        <IconButton icon="options-outline" label="Préférences de découverte" onPress={() => navigation.navigate("Preferences")} />
      </View>
      <View style={styles.flex}>{content}</View>
      {top ? (
        <View style={styles.actions}>
          <IconButton
            background={colors.surface}
            color={colors.pass}
            icon="close"
            label={`Passer ${top.firstName}`}
            onPress={() => topCard.current?.swipe("pass")}
            size={64}
            style={[styles.action, { borderColor: colors.border }]}
            testID="discover-pass"
          />
          <IconButton
            background={colors.primary}
            color={colors.onPrimary}
            icon="heart"
            label={`Aimer ${top.firstName}`}
            onPress={() => topCard.current?.swipe("like")}
            size={72}
            style={styles.action}
            testID="discover-like"
          />
        </View>
      ) : null}
      <MatchModal
        match={match}
        myPhotoUrl={own.data?.photos[0]?.url ?? null}
        onClose={() => setMatch(null)}
        onMessage={() => {
          const conversationId = match?.conversationId;
          setMatch(null);
          if (conversationId) {
            navigation.navigate("Chat", { conversationId });
          }
        }}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between" },
  flex: { flex: 1 },
  stack: { flex: 1 },
  behind: {
    ...StyleSheet.absoluteFillObject,
    borderRadius: 32,
    overflow: "hidden",
    transform: [{ scale: 0.96 }, { translateY: 10 }],
    opacity: 0.9
  },
  actions: { flexDirection: "row", justifyContent: "center", alignItems: "center", gap: spacing.xl, paddingVertical: spacing.sm },
  action: {
    borderWidth: 1,
    borderColor: "transparent",
    shadowColor: "#000",
    shadowOpacity: 0.12,
    shadowRadius: 10,
    shadowOffset: { width: 0, height: 4 },
    elevation: 4
  }
});
