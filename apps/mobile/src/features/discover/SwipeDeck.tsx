import React, { forwardRef, useImperativeHandle, useMemo, useRef } from "react";
import { Animated, PanResponder, StyleSheet, View, useWindowDimensions } from "react-native";
import type { ProfileCard } from "../../api/types";
import { radii, useTheme } from "../../theme";
import { Text } from "../../ui";
import { ProfileCardView } from "./ProfileCardView";

export type SwipeDirection = "like" | "pass";
export type SwipeDeckHandle = { swipe: (direction: SwipeDirection) => void };

type Props = {
  profiles: ProfileCard[];
  onSwipe: (profile: ProfileCard, direction: SwipeDirection) => void;
  onOpenDetails: (profile: ProfileCard) => void;
};

const SWIPE_THRESHOLD = 110;

export const SwipeDeck = forwardRef<SwipeDeckHandle, Props>(function SwipeDeck({ profiles, onSwipe, onOpenDetails }, ref) {
  const { width } = useWindowDimensions();
  const { colors } = useTheme();
  const position = useRef(new Animated.ValueXY()).current;
  const animating = useRef(false);
  const top = profiles[0];
  const next = profiles[1];

  const latest = useRef({ top, onSwipe });
  latest.current = { top, onSwipe };

  const fling = (direction: SwipeDirection) => {
    const current = latest.current.top;
    if (!current || animating.current) {
      return;
    }
    animating.current = true;
    Animated.timing(position, {
      toValue: { x: (direction === "like" ? 1 : -1) * width * 1.4, y: 40 },
      duration: 240,
      useNativeDriver: false
    }).start(() => {
      position.setValue({ x: 0, y: 0 });
      animating.current = false;
      latest.current.onSwipe(current, direction);
    });
  };

  useImperativeHandle(ref, () => ({ swipe: fling }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > SWIPE_THRESHOLD || g.vx > 0.8) {
            fling("like");
          } else if (g.dx < -SWIPE_THRESHOLD || g.vx < -0.8) {
            fling("pass");
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        },
        onPanResponderTerminate: () => {
          Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start();
        }
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [width]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [0, SWIPE_THRESHOLD], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-SWIPE_THRESHOLD, 0], outputRange: [1, 0], extrapolate: "clamp" });
  const nextScale = position.x.interpolate({
    inputRange: [-width, 0, width],
    outputRange: [1, 0.94, 1],
    extrapolate: "clamp"
  });

  if (!top) {
    return null;
  }

  return (
    <View style={styles.deck}>
      {next ? (
        <Animated.View key={next.userId} style={[styles.card, { transform: [{ scale: nextScale }] }]} pointerEvents="none">
          <ProfileCardView profile={next} />
        </Animated.View>
      ) : null}
      <Animated.View
        key={top.userId}
        testID="deck-top-card"
        style={[styles.card, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
        {...responder.panHandlers}
      >
        <ProfileCardView profile={top} onOpenDetails={() => onOpenDetails(top)} />
        <Animated.View
          style={[styles.stamp, styles.stampLike, { opacity: likeOpacity, borderColor: colors.like }]}
          pointerEvents="none"
        >
          <Text variant="heading" weight="800" style={{ color: colors.like }}>
            J’AIME
          </Text>
        </Animated.View>
        <Animated.View
          style={[styles.stamp, styles.stampPass, { opacity: passOpacity, borderColor: "#FFFFFF" }]}
          pointerEvents="none"
        >
          <Text variant="heading" weight="800" tone="inverse">
            PASSER
          </Text>
        </Animated.View>
      </Animated.View>
    </View>
  );
});

const styles = StyleSheet.create({
  deck: { flex: 1 },
  card: { ...StyleSheet.absoluteFillObject },
  stamp: {
    position: "absolute",
    top: 40,
    borderWidth: 3,
    borderRadius: radii.sm,
    paddingHorizontal: 12,
    paddingVertical: 4,
    backgroundColor: "rgba(0,0,0,0.25)"
  },
  stampLike: { left: 24, transform: [{ rotate: "-14deg" }] },
  stampPass: { right: 24, transform: [{ rotate: "14deg" }] }
});
