import React, { useCallback, useEffect, useRef, useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigation, type NavigationProp } from "@react-navigation/native";
import { errorMessage, isApiError } from "../../api/client";
import { fetchDiscovery, swipe } from "../../api/matching";
import { queryKeys } from "../../api/queryKeys";
import type { PublicProfile } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { useShowMatch } from "../../features/discover/MatchCenter";
import { swipedSet } from "../../features/discover/swiped";
import { SwipeDeck, type SwipeDeckHandle, type SwipeDirection } from "../../features/discover/SwipeDeck";
import type { AppStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { EmptyState, ErrorState, IconButton, LoadingState, Screen, Text, useToast } from "../../ui";

export default function DiscoverScreen() {
  const { colors } = useTheme();
  const navigation = useNavigation<NavigationProp<AppStackParamList>>();
  const queryClient = useQueryClient();
  const toast = useToast();
  const showMatch = useShowMatch();
  const deck = useRef<SwipeDeckHandle>(null);
  const [queue, setQueue] = useState<PublicProfile[]>([]);
  const { user } = useAuth();
  const handled = useRef(swipedSet(user?.id ?? "anonymous"));

  const discovery = useQuery({ queryKey: queryKeys.discovery, queryFn: () => fetchDiscovery(10), staleTime: 0 });

  // Merge freshly fetched candidates into the local queue (no duplicates).
  useEffect(() => {
    if (!discovery.data) return;
    setQueue((current) => {
      const known = new Set(current.map((p) => p.id));
      const fresh = discovery.data.filter((p) => !known.has(p.id) && !handled.current.has(p.id));
      return fresh.length ? [...current, ...fresh] : current;
    });
  }, [discovery.data]);

  // Prefetch the next batch before running out.
  useEffect(() => {
    if (queue.length <= 2 && !discovery.isFetching && discovery.data && discovery.data.length > 0) {
      void discovery.refetch();
    }
  }, [queue.length, discovery]);

  const onSwipe = useCallback(
    async (profile: PublicProfile, direction: SwipeDirection) => {
      handled.current.add(profile.id);
      setQueue((current) => current.filter((p) => p.id !== profile.id));
      try {
        const result = await swipe(profile.id, direction);
        if (result.matched && result.match) {
          showMatch(result.match);
          void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
        }
      } catch (error) {
        if (!isApiError(error, "already_swiped") && !isApiError(error, "profile_not_available")) {
          toast.show(errorMessage(error, "Action non enregistrée."), "error");
        }
      }
    },
    [queryClient, showMatch, toast]
  );

  const openProfile = (profile: PublicProfile) =>
    navigation.navigate("ProfileDetail", { userId: profile.id, profile, fromDiscovery: true });

  // Likes/passes made from the profile detail screen are reflected on return.
  useEffect(() => {
    const unsubscribe = navigation.addListener("focus", () => {
      setQueue((current) => current.filter((p) => !handled.current.has(p.id)));
    });
    return unsubscribe;
  }, [navigation]);

  let body: React.ReactNode;
  if (discovery.isPending && queue.length === 0) {
    body = <LoadingState label="Recherche de profils…" />;
  } else if (discovery.isError && queue.length === 0) {
    body = isApiError(discovery.error, "profile_incomplete") ? (
      <EmptyState icon="person-circle-outline" title="Profil incomplet" message={discovery.error.message} />
    ) : (
      <ErrorState message={errorMessage(discovery.error)} onRetry={() => void discovery.refetch()} />
    );
  } else if (queue.length === 0) {
    body = (
      <EmptyState
        icon="sparkles-outline"
        title="Vous avez fait le tour"
        message="Revenez plus tard ou élargissez vos critères (distance, âge) pour découvrir de nouveaux profils."
        actionLabel="Modifier mes critères"
        onAction={() => navigation.navigate("Preferences")}
      />
    );
  } else {
    body = (
      <>
        <View style={styles.deckArea}>
          <SwipeDeck ref={deck} profiles={queue} onSwipe={(p, d) => void onSwipe(p, d)} onOpen={openProfile} />
        </View>
        <View style={styles.actions}>
          <IconButton
            icon="close"
            label="Passer"
            size={32}
            diameter={64}
            color={colors.pass}
            background={colors.surface}
            onPress={() => deck.current?.swipe("pass")}
            testID="action-pass"
          />
          <IconButton
            icon="information"
            label="Voir le profil"
            size={24}
            diameter={48}
            color={colors.accent}
            background={colors.surface}
            onPress={() => queue[0] && openProfile(queue[0])}
          />
          <IconButton
            icon="heart"
            label="J'aime"
            size={32}
            diameter={64}
            color={colors.primaryText}
            background={colors.primary}
            onPress={() => deck.current?.swipe("like")}
            testID="action-like"
          />
        </View>
      </>
    );
  }

  return (
    <Screen>
      <View style={styles.header}>
        <Text variant="title">Découvrir</Text>
        <IconButton
          icon="options-outline"
          label="Critères de recherche"
          onPress={() => navigation.navigate("Preferences")}
        />
      </View>
      {body}
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingVertical: 8 },
  deckArea: { flex: 1, marginTop: 4 },
  actions: { flexDirection: "row", justifyContent: "center", alignItems: "center", gap: 24, paddingTop: 16 }
});
