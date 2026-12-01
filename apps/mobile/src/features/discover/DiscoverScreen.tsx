import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { ApiError, errorMessage } from "../../api/client";
import { discover, resetPasses, swipe } from "../../api/matching";
import { queryKeys } from "../../api/queryKeys";
import type { MatchSummary, ProfileCard } from "../../api/types";
import type { TabScreenProps } from "../../navigation/types";
import { useMyProfile } from "../../state/queries";
import { markMatchCelebrated, markRecentLike } from "../../state/realtime";
import { useStyles } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { EmptyState, ErrorState, Header, IconButton, LoadingState, Screen, showToast } from "../../ui";
import { MatchCelebration } from "./MatchCelebration";
import { SwipeDeck, type SwipeDeckHandle, type SwipeDirection } from "./SwipeDeck";

const BATCH = 10;
const REFILL_AT = 3;

export function DiscoverScreen({ navigation }: TabScreenProps<"Discover">) {
  const styles = useStyles(makeStyles);
  const queryClient = useQueryClient();
  const myProfile = useMyProfile();
  const deck = useRef<SwipeDeckHandle>(null);
  const [queue, setQueue] = useState<ProfileCard[]>([]);
  const [status, setStatus] = useState<"loading" | "ready" | "error">("loading");
  const [error, setError] = useState("");
  const [exhausted, setExhausted] = useState(false);
  const [match, setMatch] = useState<MatchSummary | null>(null);
  const fetching = useRef(false);
  const decided = useRef(new Set<string>());

  const sharedSlugs = useMemo(
    () => new Set(myProfile.data?.profile?.interests.map((i) => i.slug) ?? []),
    [myProfile.data]
  );

  const load = useCallback(async (replace: boolean) => {
    if (fetching.current) return;
    fetching.current = true;
    try {
      const batch = await discover(BATCH);
      setQueue((q) => {
        const base = replace ? [] : q;
        const known = new Set(base.map((p) => p.userId));
        const fresh = batch.filter((p) => !known.has(p.userId) && !decided.current.has(p.userId));
        if (fresh.length === 0) setExhausted(true);
        return [...base, ...fresh];
      });
      setStatus("ready");
    } catch (err) {
      setError(errorMessage(err));
      setStatus((s) => (s === "loading" ? "error" : s));
    } finally {
      fetching.current = false;
    }
  }, []);

  useEffect(() => {
    void load(true);
  }, [load]);

  // Fresh profiles may appear when preferences change.
  useEffect(
    () =>
      navigation.addListener("focus", () => {
        if (queue.length === 0) {
          setExhausted(false);
          void load(true);
        }
      }),
    [navigation, queue.length, load]
  );

  useEffect(() => {
    if (status === "ready" && queue.length < REFILL_AT && !exhausted) {
      void load(false);
    }
  }, [queue.length, status, exhausted, load]);

  const decide = useCallback(
    async (profile: ProfileCard, direction: SwipeDirection) => {
      decided.current.add(profile.userId);
      if (direction === "like") markRecentLike(profile.userId);
      setQueue((q) => q.filter((p) => p.userId !== profile.userId));
      try {
        const result = await swipe(profile.userId, direction);
        if (result.matched && result.match) {
          markMatchCelebrated(result.match.id);
          setMatch(result.match);
          void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
        }
      } catch (err) {
        if (err instanceof ApiError && (err.code === "already_swiped" || err.code === "profile_not_found")) {
          return;
        }
        decided.current.delete(profile.userId);
        setQueue((q) => [profile, ...q]);
        showToast(errorMessage(err), "error");
      }
    },
    [queryClient]
  );

  const revisit = async () => {
    try {
      const res = await resetPasses();
      decided.current.clear();
      setExhausted(false);
      showToast(res.reset > 0 ? "Les profils passés vont réapparaître." : "Aucun profil passé à revoir.", "success");
      void load(true);
    } catch (err) {
      showToast(errorMessage(err), "error");
    }
  };

  const top = queue[0];
  let body: React.ReactNode;
  if (status === "loading") {
    body = <LoadingState label="Recherche de profils…" />;
  } else if (status === "error" && queue.length === 0) {
    body = <ErrorState message={error} onRetry={() => void load(true)} />;
  } else if (!top) {
    body = (
      <EmptyState
        actionLabel="Ajuster mes préférences"
        icon="sparkles-outline"
        message="Vous avez vu tous les profils qui correspondent à vos critères. Revenez plus tard, élargissez vos préférences ou revoyez les profils passés."
        onAction={() => navigation.navigate("Settings")}
        testID="discover-empty"
        title="C'est tout pour le moment"
      />
    );
  } else {
    body = (
      <>
        <View style={styles.deck}>
          <SwipeDeck
            onOpen={(p) => navigation.navigate("ProfileDetail", { userId: p.userId })}
            onSwipe={decide}
            profiles={queue}
            ref={deck}
            sharedSlugs={sharedSlugs}
          />
        </View>
        <View style={styles.actions}>
          <IconButton
            background="surface"
            color="textMuted"
            icon="close"
            label={`Passer ${top.firstName}`}
            onPress={() => deck.current?.swipe("pass")}
            size={30}
            style={styles.action}
            testID="discover-pass"
          />
          <IconButton
            background="surface"
            color="accent"
            icon="information"
            label={`Voir le profil de ${top.firstName}`}
            onPress={() => navigation.navigate("ProfileDetail", { userId: top.userId })}
            size={22}
            style={styles.actionSmall}
          />
          <IconButton
            background="primary"
            color="onPrimary"
            icon="heart"
            label={`J'aime ${top.firstName}`}
            onPress={() => deck.current?.swipe("like")}
            size={30}
            style={styles.action}
            testID="discover-like"
          />
        </View>
      </>
    );
  }

  return (
    <Screen testID="discover-screen">
      <Header
        right={
          <IconButton
            icon="refresh"
            label="Revoir les profils passés"
            onPress={() => void revisit()}
            testID="discover-revisit"
          />
        }
        title="Découvrir"
      />
      <View style={styles.body}>{body}</View>
      <MatchCelebration
        match={match}
        me={myProfile.data?.profile ?? null}
        onChat={(m) => {
          setMatch(null);
          navigation.navigate("Chat", { matchId: m.id });
        }}
        onClose={() => setMatch(null)}
      />
    </Screen>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    body: {
      flex: 1,
      paddingHorizontal: t.spacing.md,
      paddingBottom: t.spacing.sm,
      width: "100%",
      maxWidth: 520,
      alignSelf: "center"
    },
    deck: { flex: 1 },
    actions: {
      flexDirection: "row",
      justifyContent: "center",
      alignItems: "center",
      gap: t.spacing.lg,
      paddingVertical: t.spacing.md
    },
    action: {
      shadowColor: t.colors.shadow,
      shadowOpacity: 0.12,
      shadowRadius: 12,
      shadowOffset: { width: 0, height: 4 },
      elevation: 4,
      borderWidth: 1,
      borderColor: t.colors.border
    },
    actionSmall: { borderWidth: 1, borderColor: t.colors.border }
  });
