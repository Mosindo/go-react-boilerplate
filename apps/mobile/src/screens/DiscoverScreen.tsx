import React, { useCallback, useEffect, useRef, useState } from "react";
import { StyleSheet, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { useQueryClient } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../api/client";
import { discoveryApi } from "../api/dating";
import type { MatchSummary, PublicProfile, SwipeAction } from "../api/types";
import { MatchModal } from "../features/discover/MatchModal";
import { SwipeCard, type SwipeCardHandle } from "../features/discover/SwipeCard";
import { useMyProfile } from "../hooks/queries";
import { queryKeys } from "../lib/queryClient";
import type { TabScreenProps } from "../navigation/types";
import { EmptyView, ErrorView, showToast } from "../shared/feedback";
import { IconButton, Loader, Text, colors, spacing } from "../shared/ui";

const PREFETCH_THRESHOLD = 3;

export default function DiscoverScreen({ navigation }: TabScreenProps<"Discover">) {
  const queryClient = useQueryClient();
  const me = useMyProfile();
  const [deck, setDeck] = useState<PublicProfile[]>([]);
  const [loading, setLoading] = useState(true);
  const [exhausted, setExhausted] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [match, setMatch] = useState<MatchSummary | null>(null);
  const cardRef = useRef<SwipeCardHandle>(null);
  const deckRef = useRef<PublicProfile[]>([]);
  const fetching = useRef(false);
  const preferencesVersion = me.data?.preferences;

  deckRef.current = deck;

  const loadMore = useCallback(async (reset = false) => {
    if (fetching.current) {
      return;
    }
    fetching.current = true;
    setLoading(true);
    setError(null);
    try {
      const current = reset ? [] : deckRef.current;
      const { profiles } = await discoveryApi.feed(current.map((p) => p.userId));
      const known = new Set(current.map((p) => p.userId));
      const fresh = profiles.filter((p) => !known.has(p.userId));
      setDeck(reset ? fresh : (d) => [...d, ...fresh]);
      setExhausted(fresh.length === 0);
    } catch (err) {
      setError(errorMessage(err, "Impossible de charger de nouveaux profils."));
    } finally {
      fetching.current = false;
      setLoading(false);
    }
  }, []);

  // Reload from scratch whenever the preferences change.
  useEffect(() => {
    void loadMore(true);
  }, [loadMore, preferencesVersion]);

  useEffect(() => {
    if (!loading && !exhausted && !error && deck.length < PREFETCH_THRESHOLD) {
      void loadMore();
    }
  }, [deck.length, error, exhausted, loadMore, loading]);

  const onSwiped = useCallback(
    async (profile: PublicProfile, action: SwipeAction) => {
      setDeck((d) => d.filter((p) => p.userId !== profile.userId));
      try {
        const result = await discoveryApi.swipe(profile.userId, action);
        if (result.match) {
          setMatch(result.match);
          void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
        }
      } catch (err) {
        if (err instanceof ApiError && (err.code === "already_swiped" || err.code === "profile_not_found")) {
          return;
        }
        showToast({ title: "Action non enregistrée", body: errorMessage(err), tone: "danger" });
      }
    },
    [queryClient]
  );

  const top = deck[0];
  const next = deck[1];
  const myPhoto = me.data?.photos[0]?.url ?? null;

  return (
    <SafeAreaView edges={["top", "left", "right"]} style={styles.safe} testID="discover-screen">
      <View style={styles.header}>
        <Text style={styles.logo} weight="bold">
          lueur
        </Text>
        <IconButton icon="options-outline" label="Préférences de découverte" onPress={() => navigation.navigate("Preferences")} size={40} />
      </View>

      <View style={styles.deck}>
        <View style={styles.cardArea}>
        {top ? (
          <>
            {next ? (
              <View pointerEvents="none" style={styles.nextCard}>
                <SwipeCard onOpenProfile={() => undefined} onSwiped={() => undefined} profile={next} />
              </View>
            ) : null}
            <SwipeCard
              key={top.userId}
              onOpenProfile={() => navigation.navigate("ProfileView", { userId: top.userId })}
              onSwiped={(action) => void onSwiped(top, action)}
              profile={top}
              ref={cardRef}
            />
          </>
        ) : loading ? (
          <Loader fullScreen label="Recherche de profils près de vous…" />
        ) : error ? (
          <ErrorView message={error} onAction={() => void loadMore(true)} />
        ) : (
          <EmptyView
            actionLabel="Élargir mes critères"
            message="Vous avez vu tous les profils correspondant à vos critères pour le moment. Revenez bientôt ou élargissez votre recherche."
            onAction={() => navigation.navigate("Preferences")}
            testID="discover-empty"
            title="Plus personne pour l'instant"
          />
        )}
        </View>
      </View>

      {top ? (
        <View style={styles.actions}>
          <IconButton color={colors.pass} elevated icon="close" label="Passer" onPress={() => cardRef.current?.swipe("pass")} size={64} testID="discover-pass" />
          <IconButton
            color={colors.secondary}
            icon="person-outline"
            label="Voir le profil complet"
            onPress={() => navigation.navigate("ProfileView", { userId: top.userId })}
            size={48}
          />
          <IconButton
            background={colors.primary}
            color={colors.primaryForeground}
            elevated
            icon="heart"
            label="J'aime"
            onPress={() => cardRef.current?.swipe("like")}
            size={64}
            testID="discover-like"
          />
        </View>
      ) : null}

      <MatchModal
        match={match}
        myName={me.data?.profile?.firstName ?? ""}
        myPhotoUrl={myPhoto}
        onClose={() => setMatch(null)}
        onMessage={(m) => {
          setMatch(null);
          navigation.navigate("Chat", { matchId: m.id, userId: m.user.userId, name: m.user.firstName, photoUrl: m.user.photoUrl });
        }}
      />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: {
    flex: 1,
    backgroundColor: colors.background
  },
  header: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.sm
  },
  logo: {
    fontSize: 28,
    lineHeight: 34,
    color: colors.primary,
    letterSpacing: -1
  },
  deck: {
    flex: 1,
    width: "100%",
    maxWidth: 520,
    alignSelf: "center",
    paddingHorizontal: spacing.md,
    paddingTop: spacing.xs
  },
  cardArea: {
    flex: 1,
    justifyContent: "center"
  },
  nextCard: {
    ...StyleSheet.absoluteFillObject,
    transform: [{ scale: 0.95 }, { translateY: 12 }],
    opacity: 0.6
  },
  actions: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "center",
    gap: spacing.xl,
    paddingVertical: spacing.lg
  }
});
