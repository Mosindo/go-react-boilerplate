import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Image, StyleSheet, View } from "react-native";
import { useNavigation } from "@react-navigation/native";
import type { NativeStackNavigationProp } from "@react-navigation/native-stack";
import { useQueryClient } from "@tanstack/react-query";
import { ApiError, errorMessage, resolveMediaUrl } from "../../api/client";
import { discoveryApi } from "../../api/endpoints";
import type { Match, ProfileCard } from "../../api/types";
import { keys, useDeck, useMyProfile } from "../../hooks/queries";
import type { AppStackParamList } from "../../navigation/types";
import { acknowledgeMatch } from "../../realtime/acknowledged";
import { spacing, useTheme } from "../../theme";
import { EmptyState, ErrorState, Header, IconButton, LoadingState, Screen, Text, showToast } from "../../ui";
import { MatchModal } from "./MatchModal";
import { SwipeDeck, type SwipeDeckHandle, type SwipeDirection } from "./SwipeDeck";
import { useDiscoverEvents } from "./events";

type Nav = NativeStackNavigationProp<AppStackParamList>;

export function DiscoverScreen() {
  const { colors } = useTheme();
  const navigation = useNavigation<Nav>();
  const client = useQueryClient();
  const me = useMyProfile().data?.profile;
  const deck = useDeck(true);
  const deckRef = useRef<SwipeDeckHandle>(null);
  const [handled, setHandled] = useState<Set<string>>(() => new Set());
  const [match, setMatch] = useState<Match | null>(null);

  const queue = useMemo(() => (deck.data ?? []).filter((p) => !handled.has(p.userId)), [deck.data, handled]);

  // Prefetch upcoming photos so cards appear instantly.
  useEffect(() => {
    queue.slice(0, 3).forEach((p) => {
      const url = p.photos[0]?.url;
      if (url) {
        void Image.prefetch(resolveMediaUrl(url)).catch(() => undefined);
      }
    });
  }, [queue]);

  // Fetch the next batch when running low.
  useEffect(() => {
    if (deck.data && deck.data.length > 0 && queue.length <= 2 && !deck.isFetching) {
      void deck.refetch();
    }
  }, [queue.length, deck]);

  const record = useCallback(
    async (profile: ProfileCard, direction: SwipeDirection) => {
      setHandled((prev) => new Set(prev).add(profile.userId));
      try {
        const result = direction === "like" ? await discoveryApi.like(profile.userId) : await discoveryApi.pass(profile.userId);
        if (result.matched && result.match) {
          acknowledgeMatch(result.match.id);
          setMatch(result.match);
          void client.invalidateQueries({ queryKey: keys.conversations });
        }
      } catch (e) {
        if (!(e instanceof ApiError && e.code === "already_swiped")) {
          showToast(errorMessage(e), "error");
        }
      }
    },
    [client]
  );

  useDiscoverEvents(record);

  const openDetails = (profile: ProfileCard) =>
    navigation.navigate("ProfileDetail", { userId: profile.userId, fromDiscover: true });

  const refresh = () => {
    setHandled(new Set());
    void client.invalidateQueries({ queryKey: keys.deck });
  };

  let content: React.ReactNode;
  if (deck.isLoading) {
    content = <LoadingState label="On cherche des personnes pour vous…" />;
  } else if (deck.isError) {
    content = <ErrorState message={errorMessage(deck.error)} onRetry={refresh} />;
  } else if (queue.length === 0) {
    content = deck.isFetching ? (
      <LoadingState />
    ) : (
      <EmptyState
        icon="sparkles-outline"
        title="Vous avez fait le tour"
        message="Revenez plus tard ou élargissez vos préférences (âge, distance) pour découvrir plus de monde."
        actionLabel="Modifier mes préférences"
        onAction={() => navigation.navigate("Preferences")}
      />
    );
  } else {
    content = (
      <>
        <View style={styles.deck}>
          <SwipeDeck ref={deckRef} profiles={queue} onSwipe={record} onOpenDetails={openDetails} />
        </View>
        <View style={styles.actions}>
          <IconButton
            testID="deck-pass"
            icon="close"
            label="Passer"
            size={64}
            color={colors.pass}
            background={colors.surfaceAlt}
            onPress={() => deckRef.current?.swipe("pass")}
          />
          <IconButton
            icon="information"
            label="Voir le profil complet"
            size={48}
            color={colors.textMuted}
            background={colors.surfaceAlt}
            onPress={() => queue[0] && openDetails(queue[0])}
          />
          <IconButton
            testID="deck-like"
            icon="heart"
            label="J'aime"
            size={64}
            color={colors.onPrimary}
            background={colors.like}
            onPress={() => deckRef.current?.swipe("like")}
          />
        </View>
      </>
    );
  }

  return (
    <Screen>
      <Header
        title="Découvrir"
        right={
          <IconButton
            icon="options-outline"
            label="Préférences de recherche"
            onPress={() => navigation.navigate("Preferences")}
          />
        }
      />
      {me && !me.isVisible ? (
        <View style={[styles.banner, { backgroundColor: colors.primarySoft }]}>
          <Text variant="caption" tone="primary" weight="600">
            Votre profil est en pause : vous pouvez découvrir, mais personne ne vous voit.
          </Text>
        </View>
      ) : null}
      {content}
      <MatchModal
        match={match}
        onClose={() => setMatch(null)}
        onMessage={(m) => {
          setMatch(null);
          navigation.navigate("Chat", { conversationId: m.conversationId });
        }}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  deck: { flex: 1, marginHorizontal: spacing.md, marginTop: spacing.xs },
  actions: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "center",
    gap: spacing.xl,
    paddingVertical: spacing.md
  },
  banner: { marginHorizontal: spacing.md, padding: spacing.sm, borderRadius: 12, marginBottom: spacing.xs }
});
