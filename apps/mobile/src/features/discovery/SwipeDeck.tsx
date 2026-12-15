import React, { forwardRef, useImperativeHandle, useMemo, useRef } from "react";
import { Animated, PanResponder, StyleSheet, View, useWindowDimensions } from "react-native";
import type { ProfileCard, SwipeAction } from "../../api/types";
import { Text } from "../../components";
import { useTheme } from "../../theme/ThemeProvider";
import { ProfileCardView } from "./ProfileCardView";

const SWIPE_THRESHOLD = 110;

export type SwipeDeckHandle = {
  swipe: (action: SwipeAction) => void;
};

type Props = {
  cards: ProfileCard[];
  onSwipe: (card: ProfileCard, action: SwipeAction) => void;
  onOpenDetails: (card: ProfileCard) => void;
};

/**
 * Swipeable stack built on Animated + PanResponder (no extra native
 * dependency). Buttons trigger the same animation through the ref, so the
 * gesture is never the only way to act (accessibility).
 */
export const SwipeDeck = forwardRef<SwipeDeckHandle, Props>(function SwipeDeck({ cards, onSwipe, onOpenDetails }, ref) {
  const { colors, radii } = useTheme();
  const { width } = useWindowDimensions();
  const position = useRef(new Animated.ValueXY()).current;
  const animating = useRef(false);
  const top = cards[0];
  const next = cards[1];

  const latest = useRef({ top, onSwipe });
  latest.current = { top, onSwipe };

  const flyOut = (action: SwipeAction, velocityX = 0) => {
    const current = latest.current.top;
    if (!current || animating.current) return;
    animating.current = true;
    const direction = action === "like" ? 1 : -1;
    Animated.timing(position, {
      toValue: { x: direction * (width + 120), y: 30 },
      duration: Math.max(160, 260 - Math.abs(velocityX) * 40),
      useNativeDriver: false
    }).start(() => {
      position.setValue({ x: 0, y: 0 });
      animating.current = false;
      latest.current.onSwipe(current, action);
    });
  };

  useImperativeHandle(ref, () => ({ swipe: (action) => flyOut(action) }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > SWIPE_THRESHOLD || g.vx > 0.8) {
            flyOut("like", g.vx);
          } else if (g.dx < -SWIPE_THRESHOLD || g.vx < -0.8) {
            flyOut("pass", g.vx);
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        },
        onPanResponderTerminate: () => {
          Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start();
        }
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [position, width]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [20, SWIPE_THRESHOLD], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-SWIPE_THRESHOLD, -20], outputRange: [1, 0], extrapolate: "clamp" });
  const nextScale = position.x.interpolate({
    inputRange: [-width, 0, width],
    outputRange: [1, 0.95, 1],
    extrapolate: "clamp"
  });

  return (
    <View style={styles.deck}>
      {next ? (
        <Animated.View
          key={next.userId}
          style={[StyleSheet.absoluteFill, { transform: [{ scale: nextScale }] }]}
          pointerEvents="none"
        >
          <ProfileCardView card={next} onOpenDetails={() => undefined} inert />
        </Animated.View>
      ) : null}
      {top ? (
        <Animated.View
          key={top.userId}
          {...responder.panHandlers}
          style={[StyleSheet.absoluteFill, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
        >
          <ProfileCardView card={top} onOpenDetails={() => onOpenDetails(top)} />
          <Animated.View
            pointerEvents="none"
            style={[
              styles.stamp,
              styles.stampLeft,
              { borderColor: colors.success, borderRadius: radii.sm, opacity: likeOpacity }
            ]}
          >
            <Text variant="heading" style={{ color: colors.success }}>
              J’AIME
            </Text>
          </Animated.View>
          <Animated.View
            pointerEvents="none"
            style={[
              styles.stamp,
              styles.stampRight,
              { borderColor: colors.danger, borderRadius: radii.sm, opacity: passOpacity }
            ]}
          >
            <Text variant="heading" style={{ color: colors.danger }}>
              PASSER
            </Text>
          </Animated.View>
        </Animated.View>
      ) : null}
    </View>
  );
});

const styles = StyleSheet.create({
  deck: { flex: 1 },
  stamp: {
    position: "absolute",
    top: 40,
    borderWidth: 3,
    paddingHorizontal: 10,
    paddingVertical: 4,
    backgroundColor: "rgba(255,255,255,0.85)"
  },
  stampLeft: { left: 24, transform: [{ rotate: "-14deg" }] },
  stampRight: { right: 24, transform: [{ rotate: "14deg" }] }
});
