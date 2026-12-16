import React, { useEffect, useMemo, useRef } from "react";
import { Animated, PanResponder, StyleSheet, View, useWindowDimensions } from "react-native";
import type { ProfileCard, SwipeAction } from "../../api/types";
import { useTheme } from "../../theme";
import { Text } from "../../ui";
import { ProfileCardView } from "./ProfileCardView";

const SWIPE_THRESHOLD = 0.28;

type Props = {
  profiles: ProfileCard[];
  onSwipe: (profile: ProfileCard, action: SwipeAction) => void;
  onOpen: (profile: ProfileCard) => void;
};

export type SwipeDeckHandle = { swipe: (action: SwipeAction) => void };

/**
 * Card stack with drag gestures (built-in Animated + PanResponder, no extra
 * dependency). Buttons trigger the same animation via the imperative handle.
 */
export const SwipeDeck = React.forwardRef<SwipeDeckHandle, Props>(function SwipeDeck({ profiles, onSwipe, onOpen }, ref) {
  const { width } = useWindowDimensions();
  const { colors, radii } = useTheme();
  const position = useRef(new Animated.ValueXY()).current;
  const top = profiles[0];
  const next = profiles[1];
  const topRef = useRef(top);
  topRef.current = top;
  const animating = useRef(false);

  useEffect(() => {
    position.setValue({ x: 0, y: 0 });
    animating.current = false;
  }, [position, top?.userId]);

  const fling = (action: SwipeAction) => {
    const current = topRef.current;
    if (!current || animating.current) {
      return;
    }
    animating.current = true;
    Animated.timing(position, {
      toValue: { x: (action === "like" ? 1 : -1) * width * 1.4, y: 30 },
      duration: 240,
      useNativeDriver: false
    }).start(() => onSwipe(current, action));
  };

  React.useImperativeHandle(ref, () => ({ swipe: fling }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > width * SWIPE_THRESHOLD || g.vx > 1.2) {
            fling("like");
          } else if (g.dx < -width * SWIPE_THRESHOLD || g.vx < -1.2) {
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

  if (!top) {
    return null;
  }

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [0, width * 0.25], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-width * 0.25, 0], outputRange: [1, 0], extrapolate: "clamp" });
  const nextScale = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: [1, 0.95, 1], extrapolate: "clamp" });

  return (
    <View style={styles.deck}>
      {next ? (
        <Animated.View key={next.userId} style={[styles.card, { transform: [{ scale: nextScale }] }]}>
          <ProfileCardView onOpen={() => onOpen(next)} profile={next} />
        </Animated.View>
      ) : null}
      <Animated.View
        key={top.userId}
        style={[styles.card, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
        testID="discovery-card"
        {...responder.panHandlers}
      >
        <ProfileCardView onOpen={() => onOpen(top)} profile={top} />
        <Animated.View style={[styles.stamp, styles.stampLeft, { opacity: likeOpacity, borderColor: colors.like, borderRadius: radii.sm }]}>
          <Text style={{ color: colors.like, fontWeight: "800", fontSize: 26, letterSpacing: 2 }}>J’AIME</Text>
        </Animated.View>
        <Animated.View style={[styles.stamp, styles.stampRight, { opacity: passOpacity, borderColor: "#FFFFFF", borderRadius: radii.sm }]}>
          <Text style={{ color: "#FFFFFF", fontWeight: "800", fontSize: 26, letterSpacing: 2 }}>PASSER</Text>
        </Animated.View>
      </Animated.View>
    </View>
  );
});

const styles = StyleSheet.create({
  deck: { flex: 1 },
  card: { ...StyleSheet.absoluteFillObject },
  stamp: { position: "absolute", top: 36, borderWidth: 3, paddingHorizontal: 12, paddingVertical: 4 },
  stampLeft: { left: 24, transform: [{ rotate: "-14deg" }] },
  stampRight: { right: 24, transform: [{ rotate: "14deg" }] }
});
