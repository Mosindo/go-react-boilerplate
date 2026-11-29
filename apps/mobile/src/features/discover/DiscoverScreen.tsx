import React, { useCallback, useEffect, useRef, useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQuery } from "@tanstack/react-query";
import { useFocusEffect } from "@react-navigation/native";
import * as Haptics from "expo-haptics";
import { Image } from "expo-image";
import { errorMessage } from "../../api/client";
import { mediaUrl } from "../../api/config";
import { matchingApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryClient";
import type { Decision, ProfileCard } from "../../api/types";
import { getApproximatePosition } from "../../lib/location";
import type { TabScreenProps } from "../../navigation/types";
import { useDecide, useNotifications } from "../../state/matching";
import { useSetLocation } from "../../state/profile";
import { useTheme } from "../../theme";
import { EmptyState, ErrorState, Header, IconButton, LoadingState, Screen, showToast } from "../../ui";
import { SwipeDeck, type SwipeDeckHandle } from "./SwipeDeck";

export default function DiscoverScreen({ navigation }: TabScreenProps<"Discover">) {
  const { spacing } = useTheme();
  const deck = useRef<SwipeDeckHandle>(null);
  const seen = useRef(new Set<string>());
  const [queue, setQueue] = useState<ProfileCard[]>([]);
  const [exhausted, setExhausted] = useState(false);
  // True when the last fetch brought nothing new (e.g. only cards whose
  // decision is still in flight): avoids refetch loops until the next decision.
  const [stalled, setStalled] = useState(false);
  const decide = useDecide();
  const setLocation = useSetLocation();
  const notifications = useNotifications();

  const discover = useQuery({
    queryKey: queryKeys.discover,
    queryFn: () => matchingApi.discover(10),
    staleTime: 0
  });

  // Merge each batch into the local queue, skipping profiles already shown.
  // dataUpdatedAt changes on every successful fetch, even with identical data.
  const { data, dataUpdatedAt } = discover;
  useEffect(() => {
    if (!data) return;
    const fresh = data.profiles.filter((p) => !seen.current.has(p.userId));
    fresh.forEach((p) => seen.current.add(p.userId));
    setExhausted(data.profiles.length === 0);
    setStalled(fresh.length === 0);
    if (fresh.length > 0) setQueue((q) => [...q, ...fresh]);
  }, [data, dataUpdatedAt]);

  // Warm the image cache for the next cards.
  useEffect(() => {
    const urls = queue
      .slice(0, 4)
      .flatMap((c) => c.photos.slice(0, 2).map((p) => mediaUrl(p.url)))
      .filter((u): u is string => Boolean(u));
    if (urls.length > 0) void Image.prefetch(urls);
  }, [queue]);

  const { refetch, isFetching } = discover;
  useEffect(() => {
    if (queue.length <= 2 && !isFetching && !exhausted && !stalled && data?.readiness.ready) void refetch();
  }, [queue.length, isFetching, exhausted, stalled, refetch, data?.readiness.ready]);

  useFocusEffect(
    useCallback(() => {
      if (queue.length === 0) void refetch();
      // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [])
  );

  const onDecide = useCallback(
    (card: ProfileCard, action: Decision) => {
      setQueue((q) => q.filter((c) => c.userId !== card.userId));
      setStalled(false);
      if (action === "like") void Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Light).catch(() => undefined);
      decide.mutate(
        { userId: card.userId, action },
        {
          onError: (e) => {
            showToast(errorMessage(e), "error");
            setQueue((q) => [card, ...q]);
          }
        }
      );
    },
    [decide]
  );

  async function enableLocation() {
    try {
      const coords = await getApproximatePosition();
      await setLocation.mutateAsync(coords);
      await refetch();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  const unread = notifications.data?.unreadCount ?? 0;
  const header = (
    <Header
      title="Découvrir"
      large
      right={
        <>
          <IconButton
            icon="notifications-outline"
            label="Notifications"
            badge={unread}
            onPress={() => navigation.navigate("Notifications")}
            testID="open-notifications"
          />
          <IconButton icon="options-outline" label="Critères de recherche" onPress={() => navigation.navigate("Preferences")} />
        </>
      }
    />
  );

  let body: React.ReactNode;
  const readiness = discover.data?.readiness;
  if (discover.isPending && queue.length === 0) {
    body = <LoadingState label="Recherche de profils…" />;
  } else if (discover.isError && queue.length === 0) {
    body = <ErrorState message={errorMessage(discover.error)} onRetry={() => void refetch()} />;
  } else if (readiness && !readiness.hasLocation) {
    body = (
      <EmptyState
        icon="location-outline"
        title="Activez la localisation"
        body="Nous en avons besoin pour vous proposer des personnes proches. Seule une distance arrondie est visible."
        actionLabel="Activer la localisation"
        onAction={() => void enableLocation()}
        testID="discover-need-location"
      />
    );
  } else if (readiness && !readiness.ready) {
    body = (
      <EmptyState
        icon="person-add-outline"
        title="Complétez votre profil"
        body="Ajoutez au moins une photo et vos critères pour commencer à découvrir des profils."
        actionLabel="Modifier mon profil"
        onAction={() => navigation.navigate("EditProfile")}
      />
    );
  } else if (queue.length === 0) {
    body = (
      <EmptyState
        icon="sparkles-outline"
        title="Vous avez fait le tour"
        body="Revenez un peu plus tard ou élargissez vos critères pour voir plus de monde."
        actionLabel="Élargir mes critères"
        onAction={() => navigation.navigate("Preferences")}
        secondaryLabel="Actualiser"
        onSecondary={() => {
          setExhausted(false);
          setStalled(false);
          void refetch();
        }}
        testID="discover-empty"
      />
    );
  } else {
    body = (
      <View style={styles.flex}>
        <View style={[styles.flex, { paddingBottom: spacing.md }]}>
          <SwipeDeck
            ref={deck}
            cards={queue}
            onDecide={onDecide}
            onInfo={(card) => navigation.navigate("ProfileView", { userId: card.userId, source: "discover" })}
          />
        </View>
        <View style={[styles.actions, { paddingBottom: spacing.md }]}>
          <IconButton icon="close" label="Passer" variant="pass" size={64} onPress={() => deck.current?.swipe("pass")} testID="discover-pass" />
          <IconButton icon="heart" label="J'aime" variant="like" size={72} onPress={() => deck.current?.swipe("like")} testID="discover-like" />
        </View>
      </View>
    );
  }

  return (
    <Screen testID="discover-screen">
      {header}
      <View style={styles.content}>{body}</View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  content: { flex: 1, maxWidth: 520, width: "100%", alignSelf: "center" },
  actions: { flexDirection: "row", justifyContent: "center", alignItems: "center", gap: 36 }
});
