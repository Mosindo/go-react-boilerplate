import { useFocusEffect } from "@react-navigation/native";
import { useQueryClient } from "@tanstack/react-query";
import * as Haptics from "expo-haptics";
import React, { useCallback, useEffect, useRef, useState } from "react";
import { Platform, View } from "react-native";
import { errorMessage, isApiError } from "../../api/client";
import { discoveryApi } from "../../api/endpoints";
import type { MatchInfo, PublicProfile, SwipeAction } from "../../api/types";
import { keys, useMe } from "../../hooks/queries";
import { celebratedMatches, on, pendingLikes } from "../../lib/events";
import type { TabScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme/ThemeProvider";
import { EmptyState, ErrorState, IconButton, LoadingState, Screen, Text, toast } from "../../ui";
import { MatchModal } from "./MatchModal";
import { SwipeDeck, type SwipeDeckHandle } from "./SwipeDeck";

const REFILL_BELOW = 3;

function haptic(kind: "light" | "success") {
  if (Platform.OS === "web") return;
  void (kind === "success" ? Haptics.notificationAsync(Haptics.NotificationFeedbackType.Success) : Haptics.selectionAsync()).catch(() => undefined);
}

export function DiscoverScreen({ navigation }: TabScreenProps<"Discover">) {
  const { colors, spacing } = useTheme();
  const me = useMe();
  const queryClient = useQueryClient();
  const deck = useRef<SwipeDeckHandle>(null);
  const [queue, setQueue] = useState<PublicProfile[]>([]);
  const [loading, setLoading] = useState(true);
  const [exhausted, setExhausted] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [match, setMatch] = useState<MatchInfo | null>(null);
  const seen = useRef(new Set<string>());
  const fetching = useRef(false);

  const load = useCallback(async (reset = false) => {
    if (fetching.current) return;
    fetching.current = true;
    if (reset) {
      seen.current.clear();
      setQueue([]);
      setLoading(true);
    }
    setError(null);
    try {
      const { profiles } = await discoveryApi.next(10);
      const fresh = profiles.filter((p) => !seen.current.has(p.id));
      fresh.forEach((p) => seen.current.add(p.id));
      setQueue((q) => [...q, ...fresh]);
      setExhausted(fresh.length === 0);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      fetching.current = false;
      setLoading(false);
    }
  }, []);

  // Reload when coming back (e.g. after changing preferences) only if the deck ran out.
  const queueLength = useRef(0);
  queueLength.current = queue.length;
  useFocusEffect(
    useCallback(() => {
      if (queueLength.current === 0) void load(true);
    }, [load])
  );

  useEffect(() => {
    if (!loading && !exhausted && queue.length < REFILL_BELOW) void load();
  }, [exhausted, load, loading, queue.length]);

  const celebrate = useCallback(
    (info: MatchInfo) => {
      celebratedMatches.add(info.id);
      haptic("success");
      setMatch(info);
      void queryClient.invalidateQueries({ queryKey: keys.conversations });
    },
    [queryClient]
  );

  const record = useCallback(
    async (profile: PublicProfile, action: SwipeAction) => {
      setQueue((q) => q.filter((p) => p.id !== profile.id));
      haptic("light");
      if (action === "like") pendingLikes.add(profile.id);
      try {
        const res = await discoveryApi.swipe(profile.id, action);
        if (res.matched && res.match) celebrate(res.match);
      } catch (e) {
        if (!isApiError(e, "already_swiped") && !isApiError(e, "profile_not_found")) {
          toast(errorMessage(e), "error");
        }
      } finally {
        pendingLikes.delete(profile.id);
      }
    },
    [celebrate]
  );

  // Likes/passes made from the full profile screen.
  useEffect(
    () =>
      on("swiped", ({ userId, match: m }) => {
        setQueue((q) => q.filter((p) => p.id !== userId));
        if (m) celebrate(m);
      }),
    [celebrate]
  );

  const top = queue[0];
  const mainPhoto = me.data?.photos[0]?.url ?? null;

  return (
    <Screen>
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingVertical: spacing.xs }}>
        <Text variant="title" style={{ fontStyle: "italic", color: colors.primary }} accessibilityRole="header">
          lueur
        </Text>
        <IconButton icon="options-outline" label="Mes critères de recherche" onPress={() => navigation.navigate("Preferences")} background={colors.surface} />
      </View>

      <View style={{ flex: 1, marginVertical: spacing.sm }}>
        {loading && queue.length === 0 ? (
          <LoadingState label="On cherche des profils pour toi…" />
        ) : error && queue.length === 0 ? (
          <ErrorState message={error} onRetry={() => void load(true)} />
        ) : !top ? (
          <EmptyState
            icon="compass-outline"
            title="Tu as fait le tour pour le moment"
            message="Reviens un peu plus tard ou élargis tes critères (âge, distance) pour découvrir plus de monde."
            actionLabel="Modifier mes critères"
            onAction={() => navigation.navigate("Preferences")}
          />
        ) : (
          <SwipeDeck ref={deck} profiles={queue} onSwipe={record} onOpen={(p) => navigation.navigate("ProfileDetail", { userId: p.id, source: "discover" })} />
        )}
      </View>

      {top ? (
        <View style={{ flexDirection: "row", justifyContent: "center", alignItems: "center", gap: spacing.xl, paddingBottom: spacing.sm }}>
          <IconButton
            testID="discover-pass"
            icon="close"
            label={`Passer ${top.firstName}`}
            size={64}
            color={colors.pass}
            background={colors.surface}
            onPress={() => deck.current?.swipe("pass")}
          />
          <IconButton
            icon="person-outline"
            label={`Voir le profil de ${top.firstName}`}
            size={48}
            color={colors.accent}
            background={colors.surface}
            onPress={() => navigation.navigate("ProfileDetail", { userId: top.id, source: "discover" })}
          />
          <IconButton
            testID="discover-like"
            icon="heart"
            label={`Aimer ${top.firstName}`}
            size={64}
            color={colors.onPrimary}
            background={colors.like}
            onPress={() => deck.current?.swipe("like")}
          />
        </View>
      ) : null}

      <MatchModal
        match={match}
        myPhoto={mainPhoto}
        myName={me.data?.profile?.firstName ?? "Moi"}
        onClose={() => setMatch(null)}
        onMessage={() => {
          const id = match?.conversationId;
          setMatch(null);
          if (id) navigation.navigate("Conversation", { conversationId: id });
        }}
      />
    </Screen>
  );
}
