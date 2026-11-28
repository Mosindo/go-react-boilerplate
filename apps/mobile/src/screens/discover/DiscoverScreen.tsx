import React, { useCallback, useEffect, useRef, useState } from "react";
import { StyleSheet, View, useWindowDimensions } from "react-native";
import type { CompositeScreenProps } from "@react-navigation/native";
import type { BottomTabScreenProps } from "@react-navigation/bottom-tabs";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../../api/client";
import { matchingApi } from "../../api/matching";
import type { MatchSummary, ProfileCard } from "../../api/types";
import type { AppStackParamList, TabParamList } from "../../navigation/types";
import { likesInFlight } from "../../realtime/RealtimeProvider";
import { queryKeys } from "../../state/queryClient";
import { useMyProfile } from "../../state/queries";
import { EmptyState, ErrorState, IconButton, LoadingState, Screen, Text, colors, layout, radii, showToast, spacing } from "../../ui";
import { mergeDeck } from "../../utils/swipe";
import { MatchModal } from "./MatchModal";
import { SwipeCard, type SwipeCardHandle } from "./SwipeCard";

type Props = CompositeScreenProps<BottomTabScreenProps<TabParamList, "Discover">, NativeStackScreenProps<AppStackParamList>>;

const REFILL_AT = 3;

export default function DiscoverScreen({ navigation }: Props) {
  const client = useQueryClient();
  const { data: me } = useMyProfile();
  const { width, height } = useWindowDimensions();
  const [deck, setDeck] = useState<ProfileCard[]>([]);
  const [status, setStatus] = useState<"loading" | "ready" | "error">("loading");
  const [error, setError] = useState<string | null>(null);
  const [exhausted, setExhausted] = useState(false);
  const [match, setMatch] = useState<MatchSummary | null>(null);
  const seen = useRef(new Set<string>());
  const fetching = useRef(false);
  const cardRef = useRef<SwipeCardHandle>(null);

  const cardWidth = Math.min(width, layout.maxContentWidth) - spacing.lg * 2;
  const cardHeight = Math.min(cardWidth * 1.45, height - 280);

  const deckRef = useRef<ProfileCard[]>([]);
  const updateDeck = (next: ProfileCard[]) => {
    deckRef.current = next;
    setDeck(next);
  };

  const load = useCallback(async (reset = false) => {
    if (fetching.current) return;
    fetching.current = true;
    if (reset) {
      setStatus("loading");
      setExhausted(false);
    }
    try {
      const { profiles } = await matchingApi.discovery(10);
      const base = reset ? [] : deckRef.current;
      const merged = mergeDeck(base, profiles, seen.current);
      setExhausted(merged.length === base.length);
      updateDeck(merged);
      setStatus("ready");
    } catch (e) {
      setError(errorMessage(e));
      setStatus("error");
    } finally {
      fetching.current = false;
    }
  }, []);

  useEffect(() => {
    void load(true);
  }, [load]);

  useEffect(
    () =>
      navigation.addListener("focus", () => {
        if (deckRef.current.length === 0) void load(true);
      }),
    [navigation, load]
  );

  useEffect(() => {
    // Refresh the deck whenever discovery is invalidated (preferences changed...).
    return client.getQueryCache().subscribe((event) => {
      if (event.type === "removed" && event.query.queryKey[0] === queryKeys.discovery[0]) {
        seen.current.clear();
        void load(true);
      }
    });
  }, [client, load]);

  const onSwiped = async (profile: ProfileCard, action: "like" | "pass") => {
    seen.current.add(profile.userId);
    const next = deckRef.current.filter((c) => c.userId !== profile.userId);
    updateDeck(next);
    if (next.length <= REFILL_AT && !exhausted) void load();
    if (action === "like") likesInFlight.add(profile.userId);
    try {
      const result = await matchingApi.swipe(profile.userId, action);
      if (result.matched && result.match) {
        setMatch(result.match);
        void client.invalidateQueries({ queryKey: queryKeys.matches });
      }
    } catch (e) {
      if (e instanceof ApiError && (e.status === 404 || e.status === 409)) return; // profile gone / already answered
      showToast(errorMessage(e), "error");
    } finally {
      // Keep the guard a little longer than the request for late realtime events.
      setTimeout(() => likesInFlight.delete(profile.userId), 5000);
    }
  };

  const top = deck[0];
  const paused = me?.preferences.discoverable === false;

  return (
    <Screen edges={["top"]} testID="discover-screen">
      <View style={styles.header}>
        <Text variant="title">Découvrir</Text>
        <IconButton icon="options-outline" label="Mes critères" onPress={() => navigation.navigate("Preferences")} />
      </View>
      {paused ? (
        <View style={styles.banner}>
          <Text variant="caption" tone="accent">
            Votre profil est masqué : vous pouvez découvrir, mais personne ne vous voit. Modifiable dans Mes critères.
          </Text>
        </View>
      ) : null}

      <View style={[styles.deck, { height: cardHeight }]}>
        {status === "loading" ? <LoadingState label="On cherche des personnes près de vous…" /> : null}
        {status === "error" ? <ErrorState message={error ?? undefined} onRetry={() => void load(true)} /> : null}
        {status === "ready" && !top ? (
          <EmptyState
            icon="sparkles-outline"
            title="Personne de nouveau pour l'instant"
            message="Revenez un peu plus tard ou élargissez vos critères de distance et d'âge."
            actionLabel="Élargir mes critères"
            onAction={() => navigation.navigate("Preferences")}
            testID="discover-empty"
          />
        ) : null}
        {status === "ready"
          ? deck
              .slice(0, 2)
              .reverse()
              .map((profile) => (
                <SwipeCard
                  key={profile.userId}
                  ref={profile.userId === top?.userId ? cardRef : undefined}
                  profile={profile}
                  width={cardWidth}
                  height={cardHeight}
                  onSwiped={(direction) => void onSwiped(profile, direction)}
                  onOpenProfile={() => navigation.navigate("ProfileDetail", { userId: profile.userId })}
                />
              ))
          : null}
      </View>

      {top ? (
        <View style={styles.actions}>
          <IconButton
            icon="close"
            label={`Passer ${top.firstName}`}
            size={30}
            color={colors.pass}
            background={colors.surface}
            onPress={() => cardRef.current?.swipe("pass")}
            testID="action-pass"
          />
          <IconButton
            icon="person-outline"
            label={`Voir le profil de ${top.firstName}`}
            size={22}
            color={colors.textMuted}
            background={colors.surface}
            onPress={() => navigation.navigate("ProfileDetail", { userId: top.userId })}
          />
          <IconButton
            icon="heart"
            label={`Aimer ${top.firstName}`}
            size={30}
            color={colors.onPrimary}
            background={colors.primary}
            onPress={() => cardRef.current?.swipe("like")}
            testID="action-like"
          />
        </View>
      ) : null}

      <MatchModal
        match={match}
        myName={me?.firstName ?? ""}
        myPhotoUrl={me?.photos[0]?.url}
        onClose={() => setMatch(null)}
        onMessage={(m) => {
          setMatch(null);
          navigation.navigate("Chat", {
            conversationId: m.conversationId,
            matchId: m.matchId,
            userId: m.user.id,
            firstName: m.user.firstName,
            photoUrl: m.user.photoUrl
          });
        }}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingVertical: spacing.sm },
  banner: { backgroundColor: colors.accentSoft, borderRadius: radii.md, padding: spacing.sm, marginBottom: spacing.sm },
  deck: { alignItems: "center", justifyContent: "center", marginTop: spacing.xs },
  actions: { flexDirection: "row", justifyContent: "center", alignItems: "center", gap: spacing.xl, paddingVertical: spacing.lg }
});
