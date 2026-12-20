import React, { useCallback, useEffect, useRef, useState } from "react";
import { StyleSheet, View, type LayoutChangeEvent } from "react-native";
import { Image } from "expo-image";
import { useQueryClient } from "@tanstack/react-query";
import { useFocusEffect } from "@react-navigation/native";
import { ApiError, errorMessage } from "../../api/client";
import { fetchDiscovery, swipe } from "../../api/discovery";
import type { PublicProfile, SwipeAction } from "../../api/types";
import { Wordmark } from "../../components/BrandMark";
import { queryKeys } from "../../hooks/queryClient";
import { useOwnProfile, usePreferences } from "../../hooks/queries";
import { useMatchModal } from "../../hooks/useMatchModal";
import { subscribeSwiped } from "../../hooks/useSwipe";
import type { TabScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { EmptyState, ErrorState, IconButton, LoadingState, Screen, Text, showToast } from "../../ui";
import { SwipeCard, type SwipeCardHandle } from "./SwipeCard";

const BATCH_SIZE = 10;
const PREFETCH_WHEN_BELOW = 3;

type DeckProps = {
  onOpen: (profile: PublicProfile) => void;
  onWiden: () => void;
  hidden: boolean;
};

function Deck({ onOpen, onWiden, hidden }: DeckProps) {
  const theme = useTheme();
  const client = useQueryClient();
  const { showMatch } = useMatchModal();
  const [deck, setDeck] = useState<PublicProfile[]>([]);
  const [status, setStatus] = useState<"loading" | "idle" | "error">("loading");
  const [error, setError] = useState<string | null>(null);
  const [exhausted, setExhausted] = useState(false);
  const [size, setSize] = useState<{ width: number; height: number } | null>(null);
  const handled = useRef(new Set<string>());
  const loading = useRef(false);
  const topCard = useRef<SwipeCardHandle>(null);
  const deckRef = useRef<PublicProfile[]>([]);
  deckRef.current = deck;

  const loadMore = useCallback(async () => {
    if (loading.current) return;
    loading.current = true;
    setError(null);
    try {
      const batch = await fetchDiscovery(BATCH_SIZE);
      const known = new Set(deckRef.current.map((profile) => profile.userId));
      const fresh = batch.filter((profile) => !handled.current.has(profile.userId) && !known.has(profile.userId));
      setDeck((current) => {
        const present = new Set(current.map((profile) => profile.userId));
        return [...current, ...fresh.filter((profile) => !present.has(profile.userId))];
      });
      setExhausted(fresh.length === 0);
      setStatus("idle");
      const urls = fresh.flatMap((profile) => profile.photos.slice(0, 2).map((photo) => photo.url));
      if (urls.length > 0) {
        void Image.prefetch(urls, "memory-disk");
      }
    } catch (err) {
      setError(errorMessage(err));
      setStatus("error");
    } finally {
      loading.current = false;
    }
  }, []);

  useEffect(() => {
    void loadMore();
  }, [loadMore]);

  useEffect(() => {
    if (status === "idle" && !exhausted && deck.length < PREFETCH_WHEN_BELOW) {
      void loadMore();
    }
  }, [deck.length, exhausted, loadMore, status]);

  // When the deck is empty, give discovery another chance each time the tab regains focus.
  const emptyRef = useRef(false);
  emptyRef.current = deck.length === 0 && status !== "loading";
  useFocusEffect(
    useCallback(() => {
      if (emptyRef.current) {
        setExhausted(false);
        void loadMore();
      }
    }, [loadMore])
  );

  const removeProfile = useCallback((userId: string) => {
    handled.current.add(userId);
    setDeck((current) => current.filter((profile) => profile.userId !== userId));
  }, []);

  useEffect(() => subscribeSwiped(removeProfile), [removeProfile]);

  const onSwiped = useCallback(
    (profile: PublicProfile, action: SwipeAction) => {
      removeProfile(profile.userId);
      swipe(profile.userId, action)
        .then((result) => {
          if (result.matched && result.conversation) {
            showMatch(result.conversation);
            void client.invalidateQueries({ queryKey: queryKeys.conversations });
          }
          if (profile.likedYou) {
            void client.invalidateQueries({ queryKey: queryKeys.likes });
            void client.invalidateQueries({ queryKey: queryKeys.badges });
          }
        })
        .catch((err: unknown) => {
          if (err instanceof ApiError && (err.status === 409 || err.status === 404)) {
            return;
          }
          showToast(errorMessage(err), "error");
          handled.current.delete(profile.userId);
          setDeck((current) => [profile, ...current]);
        });
    },
    [client, removeProfile, showMatch]
  );

  const onLayout = (event: LayoutChangeEvent) => {
    const { width, height } = event.nativeEvent.layout;
    setSize({ width, height });
  };

  if (hidden) {
    return (
      <EmptyState
        icon="eye-off-outline"
        message="Votre profil est en pause : vous n'apparaissez pas et ne voyez pas de nouveaux profils."
        title="Profil en pause"
      />
    );
  }
  if (status === "loading" && deck.length === 0) {
    return <LoadingState label="On cherche des personnes pour vous…" />;
  }
  if (status === "error" && deck.length === 0) {
    return <ErrorState message={error ?? "Impossible de charger les profils."} onRetry={() => void loadMore()} />;
  }
  if (deck.length === 0) {
    return (
      <EmptyState
        actionLabel="Élargir mes critères"
        icon="compass-outline"
        message="Vous avez vu tous les profils qui correspondent à vos critères pour le moment. Revenez plus tard ou élargissez la distance et la tranche d'âge."
        onAction={onWiden}
        testID="discover-empty"
        title="C'est tout pour l'instant"
      />
    );
  }

  const visible = deck.slice(0, 2);
  return (
    <View style={styles.flex}>
      <View onLayout={onLayout} style={styles.deckArea}>
        {size
          ? [...visible].reverse().map((profile) => {
              const isTop = profile.userId === visible[0].userId;
              return (
                <SwipeCard
                  height={size.height}
                  isTop={isTop}
                  key={profile.userId}
                  onOpen={onOpen}
                  onSwiped={onSwiped}
                  profile={profile}
                  ref={isTop ? topCard : undefined}
                  width={size.width}
                />
              );
            })
          : null}
      </View>
      <View style={styles.actions}>
        <IconButton
          background="surface"
          color="pass"
          icon="close"
          label={`Passer ${visible[0].firstName}`}
          onPress={() => topCard.current?.swipe("pass")}
          size={30}
          style={[styles.action, { borderColor: theme.colors.border }]}
          testID="discover-pass"
        />
        <IconButton
          background="accent"
          color="onAccent"
          icon="heart"
          label={`Liker ${visible[0].firstName}`}
          onPress={() => topCard.current?.swipe("like")}
          size={32}
          style={[styles.action, styles.like, { borderColor: theme.colors.accent }]}
          testID="discover-like"
        />
      </View>
    </View>
  );
}

export default function DiscoverScreen({ navigation }: TabScreenProps<"Discover">) {
  const preferences = usePreferences();
  const ownProfile = useOwnProfile();
  const prefsKey = preferences.data ? JSON.stringify(preferences.data) : "loading";
  const hidden = ownProfile.data ? !ownProfile.data.isVisible : false;

  return (
    <Screen testID="discover-screen">
      <View style={styles.header}>
        <Wordmark />
        <IconButton
          icon="options-outline"
          label="Préférences de découverte"
          onPress={() => navigation.navigate("Preferences")}
          testID="discover-preferences"
        />
      </View>
      {preferences.isLoading ? (
        <LoadingState />
      ) : (
        <Deck
          hidden={hidden}
          key={`${prefsKey}-${hidden}`}
          onOpen={(profile) => navigation.navigate("ProfileDetail", { userId: profile.userId, source: "discover" })}
          onWiden={() => navigation.navigate("Preferences")}
        />
      )}
      <Text align="center" color="textSubtle" variant="caption">
        Likes illimités, toujours gratuits.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1, gap: 16 },
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between" },
  deckArea: { flex: 1, alignItems: "center" },
  actions: { flexDirection: "row", justifyContent: "center", alignItems: "center", gap: 28, paddingBottom: 4 },
  action: { borderWidth: 1 },
  like: {}
});
