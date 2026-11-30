import React, { useCallback, useEffect, useRef, useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useFocusEffect, useNavigation } from "@react-navigation/native";
import { discoveryApi, notificationsApi } from "../../api/endpoints";
import type { DiscoverProfile, SwipeAction } from "../../api/types";
import { errorMessage } from "../../lib/errors";
import { queryKeys } from "../../lib/queryKeys";
import { useTheme } from "../../theme";
import { EmptyState, ErrorState, IconButton, Loading, Screen, Text, useFeedback } from "../../ui";
import { Brand } from "../auth/Brand";
import { SwipeCard, type SwipeCardHandle } from "./SwipeCard";
import { onProfileSwiped, useSwipe } from "./useSwipe";

const PAGE_SIZE = 10;

export function DiscoverScreen() {
  const navigation = useNavigation();
  const { colors } = useTheme();
  const { toast } = useFeedback();
  const [queue, setQueue] = useState<DiscoverProfile[]>([]);
  const seen = useRef(new Set<string>());
  const topCard = useRef<SwipeCardHandle>(null);
  const swipe = useSwipe();

  const feed = useQuery({ queryKey: queryKeys.discover, queryFn: () => discoveryApi.feed(PAGE_SIZE), staleTime: 0 });
  const unread = useQuery({ queryKey: queryKeys.unread, queryFn: notificationsApi.unreadCount, refetchInterval: 60_000 });

  // Merge freshly fetched profiles into the local deck without duplicates.
  useEffect(() => {
    if (!feed.data) return;
    setQueue((current) => {
      const ids = new Set(current.map((p) => p.userId));
      const fresh = feed.data.profiles.filter((p) => !ids.has(p.userId) && !seen.current.has(p.userId));
      return [...current, ...fresh];
    });
  }, [feed.data]);

  useEffect(
    () =>
      onProfileSwiped((userId) => {
        seen.current.add(userId);
        setQueue((q) => q.filter((p) => p.userId !== userId));
      }),
    []
  );

  const { refetch, isFetching } = feed;
  // Refill the deck when it runs low, but only if the last page was full
  // (otherwise there is nobody else to show) and once per deck size, so a
  // slow swipe request can never cause a refetch loop.
  const autoFetchedAt = useRef<number | null>(null);
  useEffect(() => {
    if (queue.length > 2) {
      autoFetchedAt.current = null;
      return;
    }
    if (isFetching || !feed.data || feed.data.profiles.length < PAGE_SIZE || autoFetchedAt.current === queue.length) return;
    autoFetchedAt.current = queue.length;
    void refetch();
  }, [queue.length, isFetching, refetch, feed.data]);

  // Coming back to an empty deck looks for new members (the first focus is
  // skipped: the query is already loading).
  const focusedOnce = useRef(false);
  useFocusEffect(
    useCallback(() => {
      if (!focusedOnce.current) {
        focusedOnce.current = true;
        return;
      }
      if (queue.length === 0) void refetch();
    }, [queue.length, refetch])
  );

  const resetPasses = useMutation({
    mutationFn: discoveryApi.resetPasses,
    onSuccess: (res) => {
      seen.current.clear();
      toast(res.reset > 0 ? `${res.reset} profil${res.reset > 1 ? "s" : ""} à revoir` : "Aucun profil passé à revoir");
      void refetch();
    },
    onError: (err) => toast(errorMessage(err), "danger")
  });

  const onSwiped = useCallback(
    (profile: DiscoverProfile, action: SwipeAction) => {
      seen.current.add(profile.userId);
      setQueue((q) => q.filter((p) => p.userId !== profile.userId));
      swipe.mutate({ userId: profile.userId, action });
    },
    [swipe]
  );

  const top = queue[0];
  const reason = feed.data?.reason;

  let body: React.ReactNode;
  if (feed.isPending) {
    body = <Loading label="On cherche des personnes pour vous…" />;
  } else if (feed.isError && queue.length === 0) {
    body = <ErrorState message={errorMessage(feed.error)} onRetry={() => refetch()} />;
  } else if (!top && reason === "photo_required") {
    body = (
      <EmptyState
        actionLabel="Ajouter une photo"
        icon="camera-outline"
        message="Ajoutez au moins une photo pour découvrir des profils et être visible."
        onAction={() => navigation.navigate("EditProfile")}
        title="Une photo d'abord"
      />
    );
  } else if (!top) {
    body = (
      <EmptyState
        actionLabel={feed.isFetching ? "Recherche…" : "Actualiser"}
        icon="sparkles-outline"
        message="Vous avez vu tout le monde pour l'instant. Élargissez vos critères ou revenez plus tard."
        onAction={() => void refetch()}
        onSecondary={() => resetPasses.mutate()}
        secondaryLabel="Revoir les profils passés"
        testID="discover-empty"
        title="C'est tout pour le moment"
      />
    );
  } else {
    body = (
      <>
        <View style={styles.deck}>
          {queue
            .slice(0, 2)
            .reverse()
            .map((p) => (
              <SwipeCard
                active={p.userId === top.userId}
                key={p.userId}
                onOpen={() => navigation.navigate("Profile", { userId: p.userId, canSwipe: true })}
                onSwiped={(action) => onSwiped(p, action)}
                profile={p}
                ref={p.userId === top.userId ? topCard : undefined}
              />
            ))}
        </View>
        <View style={styles.actions}>
          <IconButton
            filled
            icon="close"
            label={`Passer ${top.firstName}`}
            onPress={() => topCard.current?.swipe("pass")}
            size={30}
            testID="discover-pass"
            tone="muted"
          />
          <IconButton
            filled
            icon="heart"
            label={`Aimer ${top.firstName}`}
            onPress={() => topCard.current?.swipe("like")}
            size={34}
            style={{ backgroundColor: colors.primarySoft, borderColor: colors.primary }}
            testID="discover-like"
            tone="primary"
          />
        </View>
      </>
    );
  }

  return (
    <Screen testID="discover-screen">
      <View style={styles.header}>
        <Brand size="small" />
        <View style={styles.headerActions}>
          <IconButton
            badge={unread.data}
            icon="notifications-outline"
            label="Notifications"
            onPress={() => navigation.navigate("Notifications")}
            testID="open-notifications"
          />
          <IconButton icon="options-outline" label="Préférences" onPress={() => navigation.navigate("Settings")} />
        </View>
      </View>
      <View style={styles.body}>{body}</View>
      {feed.isFetching && top ? (
        <Text center style={styles.fetching} tone="subtle" variant="caption">
          Chargement de nouveaux profils…
        </Text>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    paddingHorizontal: 20,
    paddingVertical: 8
  },
  headerActions: {
    flexDirection: "row",
    gap: 4
  },
  body: {
    flex: 1,
    paddingHorizontal: 16,
    paddingBottom: 12
  },
  deck: {
    flex: 1,
    width: "100%",
    maxWidth: 480,
    alignSelf: "center"
  },
  actions: {
    flexDirection: "row",
    justifyContent: "center",
    gap: 36,
    paddingTop: 16
  },
  fetching: {
    position: "absolute",
    bottom: 4,
    left: 0,
    right: 0
  }
});
