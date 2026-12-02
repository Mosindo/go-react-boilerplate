import React, { forwardRef, useImperativeHandle, useMemo, useRef } from "react";
import { Animated, PanResponder, StyleSheet, View, useWindowDimensions } from "react-native";
import type { PublicProfile, SwipeAction } from "../../api/types";
import { radii, useTheme } from "../../theme";
import { Text } from "../../ui";
import { ProfileCard } from "./ProfileCard";

const SWIPE_THRESHOLD = 110;

export type SwipeDeckHandle = { swipe: (action: SwipeAction) => void };

type SwipeDeckProps = {
  profiles: PublicProfile[];
  onSwipe: (profile: PublicProfile, action: SwipeAction) => void;
  onOpen: (profile: PublicProfile) => void;
};

/**
 * Two-card stack. The top card follows the finger; past the threshold it flies out and the
 * answer is sent. Buttons call swipe() so the same animation plays for accessibility users.
 */
export const SwipeDeck = forwardRef<SwipeDeckHandle, SwipeDeckProps>(function SwipeDeck({ profiles, onSwipe, onOpen }, ref) {
  const { colors } = useTheme();
  const { width } = useWindowDimensions();
  const position = useRef(new Animated.ValueXY()).current;
  const animating = useRef(false);
  const top = profiles[0];
  const latest = useRef({ top, onSwipe });
  latest.current = { top, onSwipe };

  const flyOut = (action: SwipeAction) => {
    const current = latest.current.top;
    if (!current || animating.current) return;
    animating.current = true;
    Animated.timing(position, {
      toValue: { x: (action === "like" ? 1 : -1) * width * 1.4, y: 40 },
      duration: 240,
      useNativeDriver: false
    }).start(() => {
      latest.current.onSwipe(current, action);
      position.setValue({ x: 0, y: 0 });
      animating.current = false;
    });
  };

  useImperativeHandle(ref, () => ({ swipe: flyOut }));

  const pan = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > SWIPE_THRESHOLD) flyOut("like");
          else if (g.dx < -SWIPE_THRESHOLD) flyOut("pass");
          else Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
        },
        onPanResponderTerminate: () => Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start()
      }),
    // flyOut reads the latest values through refs.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [position, width]
  );

  if (!top) return null;
  const next = profiles[1];
  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [20, SWIPE_THRESHOLD], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-SWIPE_THRESHOLD, -20], outputRange: [1, 0], extrapolate: "clamp" });
  const nextScale = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: [1, 0.95, 1], extrapolate: "clamp" });

  return (
    <View style={styles.deck}>
      {next ? (
        <Animated.View key={next.userId} style={[styles.card, { transform: [{ scale: nextScale }] }]} pointerEvents="none">
          <ProfileCard profile={next} onOpen={() => undefined} />
        </Animated.View>
      ) : null}
      <Animated.View
        key={top.userId}
        style={[styles.card, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
        {...pan.panHandlers}
        testID="deck-top-card"
      >
        <ProfileCard profile={top} onOpen={() => onOpen(top)} />
        <Animated.View style={[styles.stamp, styles.stampLike, { borderColor: colors.like, opacity: likeOpacity }]} pointerEvents="none">
          <Text variant="title" style={{ color: colors.like }}>
            J’AIME
          </Text>
        </Animated.View>
        <Animated.View style={[styles.stamp, styles.stampPass, { borderColor: "#FFFFFF", opacity: passOpacity }]} pointerEvents="none">
          <Text variant="title" tone="inverse">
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
  stamp: { position: "absolute", top: 36, borderWidth: 3, borderRadius: radii.sm, paddingHorizontal: 12, paddingVertical: 4 },
  stampLike: { left: 24, transform: [{ rotate: "-14deg" }] },
  stampPass: { right: 24, transform: [{ rotate: "14deg" }] }
});
