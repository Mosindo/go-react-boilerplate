import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Animated, PanResponder, Platform, StyleSheet, useWindowDimensions, View } from "react-native";
import * as Haptics from "expo-haptics";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage, isApiError } from "../../api/client";
import { discoveryApi } from "../../api/endpoints";
import type { Match, ProfileCard, SwipeAction } from "../../api/types";
import { queryKeys } from "../../hooks/queryClient";
import { useMyProfile } from "../../hooks/queries";
import type { TabScreenProps } from "../../navigation/types";
import { announcedMatches } from "../../realtime/events";
import { colors, spacing } from "../../theme/tokens";
import { EmptyState, ErrorState, IconButton, LoadingState, Screen, Text, showToast } from "../../ui";
import { onDeckDecision } from "./deckEvents";
import { MatchModal } from "./MatchModal";
import { SwipeCard } from "./SwipeCard";
import { useCandidateQueue } from "./useCandidateQueue";

const SWIPE_THRESHOLD = 110;

function haptic(kind: "light" | "success") {
  if (Platform.OS === "web") {
    return;
  }
  void (kind === "success"
    ? Haptics.notificationAsync(Haptics.NotificationFeedbackType.Success)
    : Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Light));
}

export default function DiscoverScreen({ navigation }: TabScreenProps<"Discover">) {
  const { width } = useWindowDimensions();
  const client = useQueryClient();
  const myProfile = useMyProfile();
  const { queue, loading, error, exhausted, remove, restore, refresh, track } = useCandidateQueue();
  const [match, setMatch] = useState<Match | null>(null);
  const position = useRef(new Animated.ValueXY()).current;
  const animating = useRef(false);
  const top = queue[0];
  const topRef = useRef<ProfileCard | undefined>(top);
  topRef.current = top;

  const decide = useCallback(
    async (card: ProfileCard, action: SwipeAction) => {
      const request = track(card.userId, discoveryApi.swipe(card.userId, action));
      remove(card.userId);
      try {
        const result = await request;
        if (result.matched && result.match) {
          announcedMatches.add(result.match.id);
          haptic("success");
          setMatch(result.match);
          void client.invalidateQueries({ queryKey: queryKeys.conversations });
        }
      } catch (e) {
        if (isApiError(e, "already_swiped") || isApiError(e, "profile_unavailable")) {
          return;
        }
        restore(card);
        showToast(errorMessage(e), "error");
      }
    },
    [client, remove, restore, track]
  );

  const flyOut = useCallback(
    (action: SwipeAction) => {
      const card = topRef.current;
      if (!card || animating.current) {
        return;
      }
      animating.current = true;
      haptic("light");
      Animated.timing(position, {
        toValue: { x: (action === "like" ? 1 : -1) * width * 1.4, y: 40 },
        duration: 240,
        useNativeDriver: false
      }).start(() => {
        position.setValue({ x: 0, y: 0 });
        animating.current = false;
        void decide(card, action);
      });
    },
    [decide, position, width]
  );

  useEffect(
    () =>
      onDeckDecision(({ userId, action }) => {
        if (action === "remove") {
          remove(userId);
        } else if (topRef.current?.userId === userId) {
          flyOut(action);
        }
      }),
    [flyOut, remove]
  );

  const pan = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > SWIPE_THRESHOLD) {
            flyOut("like");
          } else if (g.dx < -SWIPE_THRESHOLD) {
            flyOut("pass");
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 5, useNativeDriver: false }).start();
          }
        },
        onPanResponderTerminate: () => {
          Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start();
        }
      }),
    [flyOut, position]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({
    inputRange: [0, SWIPE_THRESHOLD],
    outputRange: [0, 1],
    extrapolate: "clamp"
  });
  const passOpacity = position.x.interpolate({
    inputRange: [-SWIPE_THRESHOLD, 0],
    outputRange: [1, 0],
    extrapolate: "clamp"
  });
  const nextScale = position.x.interpolate({
    inputRange: [-width, 0, width],
    outputRange: [1, 0.95, 1],
    extrapolate: "clamp"
  });

  const openDetail = (card: ProfileCard) => navigation.navigate("ProfileDetail", { userId: card.userId, card });

  let body: React.ReactNode;
  if (!top && loading) {
    body = <LoadingState label="On cherche des profils pour vous…" />;
  } else if (!top && error) {
    body = <ErrorState message={error} onRetry={refresh} />;
  } else if (!top && exhausted) {
    body = (
      <EmptyState
        icon="sparkles-outline"
        title="Vous avez tout vu"
        message="Revenez un peu plus tard, ou élargissez l'âge et la distance dans vos préférences."
        actionLabel="Modifier mes préférences"
        onAction={() => navigation.navigate("Preferences")}
        testID="discover-empty"
      />
    );
  } else if (top) {
    const next = queue[1];
    body = (
      <View style={styles.deck}>
        {next ? (
          <Animated.View
            key={next.userId}
            style={[styles.cardWrap, { transform: [{ scale: nextScale }] }]}
            pointerEvents="none"
          >
            <SwipeCard card={next} onOpen={() => undefined} />
          </Animated.View>
        ) : null}
        <Animated.View
          key={top.userId}
          style={[styles.cardWrap, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
          {...pan.panHandlers}
        >
          <SwipeCard card={top} onOpen={() => openDetail(top)} />
          <Animated.View style={[styles.stamp, styles.likeStamp, { opacity: likeOpacity }]} pointerEvents="none">
            <Text variant="heading" tone="accent">
              J’AIME
            </Text>
          </Animated.View>
          <Animated.View style={[styles.stamp, styles.passStamp, { opacity: passOpacity }]} pointerEvents="none">
            <Text variant="heading" tone="muted">
              PASSER
            </Text>
          </Animated.View>
        </Animated.View>
      </View>
    );
  } else {
    body = <LoadingState />;
  }

  return (
    <Screen
      title="Découvrir"
      testID="discover-screen"
      right={
        <IconButton icon="options-outline" label="Préférences" onPress={() => navigation.navigate("Preferences")} />
      }
    >
      <View style={styles.flex}>{body}</View>
      {top ? (
        <View style={styles.actions}>
          <IconButton
            icon="close"
            label={`Passer ${top.firstName}`}
            onPress={() => flyOut("pass")}
            diameter={64}
            size={30}
            color={colors.textMuted}
            background={colors.surfaceRaised}
            testID="discover-pass"
          />
          <IconButton
            icon="heart"
            label={`Aimer ${top.firstName}`}
            onPress={() => flyOut("like")}
            diameter={72}
            size={34}
            color={colors.accentText}
            background={colors.accent}
            testID="discover-like"
          />
        </View>
      ) : null}
      <MatchModal
        match={match}
        myPhotoUrl={myProfile.data?.photos[0]?.url ?? null}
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
  flex: { flex: 1 },
  deck: { flex: 1, marginHorizontal: spacing.md },
  cardWrap: { ...StyleSheet.absoluteFillObject },
  stamp: {
    position: "absolute",
    top: spacing.xxl,
    paddingHorizontal: spacing.sm,
    paddingVertical: spacing.xxs,
    borderWidth: 3,
    borderRadius: 10,
    backgroundColor: "rgba(20,16,15,0.4)"
  },
  likeStamp: { left: spacing.lg, borderColor: colors.accent, transform: [{ rotate: "-12deg" }] },
  passStamp: { right: spacing.lg, borderColor: colors.textMuted, transform: [{ rotate: "12deg" }] },
  actions: {
    flexDirection: "row",
    justifyContent: "center",
    alignItems: "center",
    gap: spacing.xxl,
    paddingVertical: spacing.md,
    paddingBottom: spacing.lg
  }
});
