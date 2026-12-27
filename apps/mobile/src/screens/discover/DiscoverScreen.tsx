import { useFocusEffect, useNavigation } from "@react-navigation/native";
import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Animated, AppState, PanResponder, StyleSheet, View, useWindowDimensions } from "react-native";
import { ApiError, errorMessage } from "../../api/client";
import { discoveryApi } from "../../api/endpoints";
import type { PublicProfile, SwipeAction } from "../../api/types";
import { showMatch } from "../../components/matchStore";
import { keys, queryClient } from "../../hooks/queryClient";
import { useOwnProfile, useUnreadNotifications } from "../../hooks/queries";
import { useTheme } from "../../theme";
import { Button, EmptyState, ErrorState, IconButton, LoadingState, Screen, Text, showToast } from "../../ui";
import { ProfileCard } from "./ProfileCard";
import { onDeckEvent } from "./deckEvents";
import { excludeIds, mergeDeck, swipeDecision } from "./deck";

const PREFETCH_BELOW = 3;
/** Photo links last at least an hour: renew an older deck before they break. */
const DECK_MAX_AGE_MS = 55 * 60_000;

/** The server suspended discovery for this user: their own profile tells why. */
function isSuspended(error: unknown): boolean {
  return error instanceof ApiError && (error.code === "profile_paused" || error.code === "profile_under_review");
}

export default function DiscoverScreen() {
  const navigation = useNavigation();
  const { colors, spacing, fonts } = useTheme();
  const { width } = useWindowDimensions();
  const unread = useUnreadNotifications();
  const own = useOwnProfile().data;

  const [deck, setDeck] = useState<PublicProfile[]>([]);
  const [status, setStatus] = useState<"loading" | "ready" | "error">("loading");
  const [error, setError] = useState<string | null>(null);
  const [exhausted, setExhausted] = useState(false);
  /** The last recorded answer, as long as it can be taken back. */
  const [undoable, setUndoable] = useState<PublicProfile | null>(null);
  const [undoing, setUndoing] = useState(false);
  const answered = useRef(new Set<string>());
  const fetching = useRef(false);
  const generation = useRef(0);
  const loadedAt = useRef(0);
  const position = useRef(new Animated.ValueXY()).current;
  const animating = useRef(false);
  const deckRef = useRef(deck);
  deckRef.current = deck;

  const load = useCallback(async (reset = false) => {
    // A reset supersedes any request in flight, whose answer is then ignored.
    if (fetching.current && !reset) return;
    fetching.current = true;
    const run = ++generation.current;
    if (reset) {
      setStatus("loading");
      setExhausted(false);
    }
    try {
      const current = reset ? [] : deckRef.current;
      const incoming = await discoveryApi.feed(excludeIds(current, answered.current));
      if (run !== generation.current) return;
      setDeck((d) => mergeDeck(reset ? [] : d, incoming, answered.current));
      setExhausted(incoming.length === 0);
      if (reset) loadedAt.current = Date.now();
      setStatus("ready");
      setError(null);
    } catch (e) {
      if (run !== generation.current) return;
      if (isSuspended(e)) void queryClient.invalidateQueries({ queryKey: keys.profile });
      setError(errorMessage(e));
      if (reset || deckRef.current.length === 0) setStatus("error");
    } finally {
      if (run === generation.current) fetching.current = false;
    }
  }, []);

  useEffect(() => {
    void load(true);
  }, [load]);

  useEffect(
    () =>
      onDeckEvent((event) => {
        if (event.type === "stale") {
          setUndoable(null);
          void load(true);
        } else {
          setUndoable((p) => (p?.userId === event.userId ? null : p));
          setDeck((d) => d.filter((p) => p.userId !== event.userId));
        }
      }),
    [load]
  );

  const isOutdated = () => loadedAt.current > 0 && Date.now() - loadedAt.current > DECK_MAX_AGE_MS;

  // Refresh when coming back to an empty deck (new people may have joined) or
  // to an old one.
  useFocusEffect(
    useCallback(() => {
      if ((deckRef.current.length === 0 && status !== "loading") || isOutdated()) {
        void load(true);
      }
      const appState = AppState.addEventListener("change", (state) => {
        if (state === "active" && isOutdated()) void load(true);
      });
      return () => appState.remove();
      // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [load])
  );

  useEffect(() => {
    if (status === "ready" && deck.length < PREFETCH_BELOW && !exhausted) {
      void load();
    }
  }, [deck.length, exhausted, load, status]);

  const commitSwipe = useCallback(async (profile: PublicProfile, action: SwipeAction) => {
    answered.current.add(profile.userId);
    setUndoable(null);
    setDeck((d) => d.filter((p) => p.userId !== profile.userId));
    try {
      const result = await discoveryApi.swipe(profile.userId, action);
      if (result.matched && result.match) {
        showMatch(result.match);
        void queryClient.invalidateQueries({ queryKey: keys.conversations });
      } else {
        setUndoable(profile);
      }
      if (action === "like") {
        void queryClient.invalidateQueries({ queryKey: keys.likes });
      }
    } catch (e) {
      if (e instanceof ApiError && (e.code === "already_swiped" || e.code === "profile_unavailable")) {
        return;
      }
      // Not recorded: put the card back so the person is not lost.
      answered.current.delete(profile.userId);
      setDeck((d) => [profile, ...d.filter((p) => p.userId !== profile.userId)]);
      if (isSuspended(e)) void queryClient.invalidateQueries({ queryKey: keys.profile });
      showToast(errorMessage(e, "Action non enregistrée, réessayez."), "error");
    }
  }, []);

  const undo = useCallback(async () => {
    if (!undoable || undoing || animating.current) return;
    setUndoing(true);
    try {
      await discoveryApi.undoSwipe(undoable.userId);
      answered.current.delete(undoable.userId);
      // A deck requested before the undo would not contain this person.
      generation.current += 1;
      fetching.current = false;
      setDeck((d) => [undoable, ...d.filter((p) => p.userId !== undoable.userId)]);
      setExhausted(false);
      setStatus("ready");
      setUndoable(null);
      void queryClient.invalidateQueries({ queryKey: keys.likes });
    } catch (e) {
      if (e instanceof ApiError && (e.code === "swipe_not_undoable" || e.code === "already_matched")) setUndoable(null);
      showToast(errorMessage(e, "Annulation impossible, réessayez."), "error");
    } finally {
      setUndoing(false);
    }
  }, [undoable, undoing]);

  const swipeOut = useCallback(
    (action: SwipeAction, dy = 0) => {
      const top = deckRef.current[0];
      if (!top || animating.current) return;
      animating.current = true;
      Animated.timing(position, {
        toValue: { x: (action === "like" ? 1 : -1) * width * 1.3, y: dy },
        duration: 230,
        useNativeDriver: false
      }).start(() => {
        position.setValue({ x: 0, y: 0 });
        animating.current = false;
        void commitSwipe(top, action);
      });
    },
    [commitSwipe, position, width]
  );

  const swipeOutRef = useRef(swipeOut);
  swipeOutRef.current = swipeOut;

  const panResponder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => !animating.current && Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          const decision = swipeDecision(g.dx, g.vx);
          if (decision) {
            swipeOutRef.current(decision, g.dy);
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        },
        onPanResponderTerminate: () => {
          Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start();
        }
      }),
    [position]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [20, 120], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-120, -20], outputRange: [1, 0], extrapolate: "clamp" });
  const nextScale = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: [1, 0.95, 1], extrapolate: "clamp" });

  const top = deck[0];
  const next = deck[1];

  let body: React.ReactNode;
  if (own?.underReview) {
    body = (
      <EmptyState
        icon="shield-outline"
        title="Profil en cours de vérification"
        message="Suite à plusieurs signalements, la découverte est suspendue le temps qu'un modérateur examine votre profil. Vos conversations restent accessibles."
        testID="discover-under-review"
      />
    );
  } else if (own && !own.isVisible) {
    body = (
      <EmptyState
        icon="pause-circle-outline"
        title="Vous êtes en pause"
        message="Votre profil n'est plus visible. Réactivez-le pour découvrir et liker de nouvelles personnes."
        actionLabel="Reprendre"
        onAction={() => navigation.navigate("Privacy")}
        testID="discover-paused"
      />
    );
  } else if (status === "loading") {
    body = <LoadingState label="On cherche des personnes pour vous…" />;
  } else if (status === "error") {
    body = <ErrorState message={error ?? "Chargement impossible."} onRetry={() => load(true)} />;
  } else if (!top) {
    body = (
      <View style={styles.empty}>
        <EmptyState
          icon="compass-outline"
          title="Vous avez fait le tour"
          message="Revenez un peu plus tard ou élargissez vos préférences (distance, âge) pour découvrir plus de profils."
          actionLabel="Actualiser"
          onAction={() => load(true)}
          testID="discover-empty"
        />
        <Button label="Modifier mes préférences" variant="ghost" onPress={() => navigation.navigate("Preferences")} />
      </View>
    );
  } else {
    body = (
      <>
        <View style={styles.deck}>
          <View style={styles.deckInner}>
            {next ? (
              <Animated.View key={next.userId} style={[styles.cardLayer, { transform: [{ scale: nextScale }] }]} pointerEvents="none">
                <ProfileCard profile={next} interactive={false} />
              </Animated.View>
            ) : null}
            <Animated.View
              key={top.userId}
              style={[styles.cardLayer, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
              {...panResponder.panHandlers}
              testID="discover-card"
              accessibilityLabel={`${top.firstName}, ${top.age} ans`}
            >
              <ProfileCard profile={top} />
              <Animated.View
                style={[styles.stamp, styles.stampLike, { borderColor: colors.success, opacity: likeOpacity }]}
                pointerEvents="none"
              >
                <Text variant="heading" style={{ color: colors.success, fontFamily: fonts.display }}>
                  J’AIME
                </Text>
              </Animated.View>
              <Animated.View
                style={[styles.stamp, styles.stampPass, { borderColor: colors.onPhoto, opacity: passOpacity }]}
                pointerEvents="none"
              >
                <Text variant="heading" tone="onPhoto" style={{ fontFamily: fonts.display }}>
                  PASSER
                </Text>
              </Animated.View>
            </Animated.View>
          </View>
        </View>
        <View style={[styles.actions, { paddingVertical: spacing.md }]}>
          <IconButton
            icon="close"
            label={`Passer ${top.firstName}`}
            size={64}
            variant="pass"
            onPress={() => swipeOut("pass")}
            testID="discover-pass"
          />
          <IconButton
            icon="information"
            label={`Voir le profil de ${top.firstName}`}
            size={48}
            variant="surface"
            onPress={() => navigation.navigate("ProfileDetail", { userId: top.userId })}
            testID="discover-info"
          />
          <IconButton
            icon="heart"
            label={`Liker ${top.firstName}`}
            size={64}
            variant="primary"
            onPress={() => swipeOut("like")}
            testID="discover-like"
          />
        </View>
      </>
    );
  }

  return (
    <Screen testID="discover-screen">
      <View style={styles.header}>
        <Text variant="title" style={{ color: colors.primary }}>
          Meetsme
        </Text>
        <View style={styles.headerActions}>
          {undoable ? (
            <IconButton
              icon="arrow-undo-outline"
              label={`Revenir sur ma réponse à ${undoable.firstName}`}
              disabled={undoing}
              onPress={() => void undo()}
              testID="discover-undo"
            />
          ) : null}
          <IconButton
            icon="notifications-outline"
            label="Notifications"
            badge={unread.data}
            onPress={() => navigation.navigate("Notifications")}
            testID="open-notifications"
          />
        </View>
      </View>
      {body}
    </Screen>
  );
}

const styles = StyleSheet.create({
  header: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", paddingVertical: 6 },
  headerActions: { flexDirection: "row", alignItems: "center", gap: 4 },
  deck: { flex: 1, marginTop: 4 },
  empty: { flex: 1, paddingBottom: 24 },
  deckInner: { flex: 1, width: "100%", maxWidth: 520, alignSelf: "center" },
  cardLayer: { ...StyleSheet.absoluteFillObject },
  actions: { flexDirection: "row", alignItems: "center", justifyContent: "center", gap: 28 },
  stamp: { position: "absolute", top: 36, borderWidth: 3, borderRadius: 10, paddingHorizontal: 12, paddingVertical: 4 },
  stampLike: { left: 24, transform: [{ rotate: "-14deg" }] },
  stampPass: { right: 24, transform: [{ rotate: "14deg" }] }
});
