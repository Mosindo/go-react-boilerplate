import React, { forwardRef, useImperativeHandle, useMemo, useRef } from "react";
import { Animated, PanResponder, StyleSheet, View, useWindowDimensions } from "react-native";
import type { PublicProfile, SwipeAction } from "../../api/types";
import { useTheme } from "../../theme/ThemeProvider";
import { Text } from "../../ui";
import { ProfileCard } from "./ProfileCard";

export type SwipeDeckHandle = { swipe: (action: SwipeAction) => void };

type Props = {
  profiles: PublicProfile[];
  onSwipe: (profile: PublicProfile, action: SwipeAction) => void;
  onOpen: (profile: PublicProfile) => void;
};

const THRESHOLD = 110;

/**
 * Card stack with drag-to-swipe built on Animated + PanResponder (no extra
 * native dependency). Buttons call `swipe()` through the ref so the same
 * animation runs for gestures and taps.
 */
export const SwipeDeck = forwardRef<SwipeDeckHandle, Props>(function SwipeDeck({ profiles, onSwipe, onOpen }, ref) {
  const { colors } = useTheme();
  const { width } = useWindowDimensions();
  const position = useRef(new Animated.ValueXY()).current;
  const animating = useRef(false);
  const top = profiles[0];
  const latest = useRef({ top, onSwipe });
  latest.current = { top, onSwipe };

  const fling = (action: SwipeAction, vx = 0) => {
    const current = latest.current.top;
    if (!current || animating.current) return;
    animating.current = true;
    const direction = action === "like" ? 1 : -1;
    Animated.timing(position, {
      toValue: { x: direction * (width * 1.4), y: 40 },
      duration: Math.max(160, 280 - Math.abs(vx) * 60),
      useNativeDriver: false
    }).start(() => {
      position.setValue({ x: 0, y: 0 });
      animating.current = false;
      latest.current.onSwipe(current, action);
    });
  };

  useImperativeHandle(ref, () => ({ swipe: (action) => fling(action) }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > THRESHOLD || g.vx > 0.8) {
            fling("like", g.vx);
          } else if (g.dx < -THRESHOLD || g.vx < -0.8) {
            fling("pass", g.vx);
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        },
        onPanResponderTerminate: () => Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start()
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [position, width]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [20, THRESHOLD], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-THRESHOLD, -20], outputRange: [1, 0], extrapolate: "clamp" });
  const nextScale = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: [1, 0.95, 1], extrapolate: "clamp" });

  return (
    <View style={{ flex: 1 }}>
      {profiles[1] ? (
        <Animated.View
          style={[StyleSheet.absoluteFill, { transform: [{ scale: nextScale }] }]}
          pointerEvents="none"
          importantForAccessibility="no-hide-descendants"
        >
          <ProfileCard key={profiles[1].id} profile={profiles[1]} onOpen={() => undefined} />
        </Animated.View>
      ) : null}
      {top ? (
        <Animated.View
          key={top.id}
          testID="discover-card"
          style={[StyleSheet.absoluteFill, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
          {...responder.panHandlers}
        >
          <ProfileCard profile={top} onOpen={() => onOpen(top)} />
          <Animated.View
            style={[styles.stamp, { left: 24, borderColor: colors.like, opacity: likeOpacity, transform: [{ rotate: "-14deg" }] }]}
            pointerEvents="none"
          >
            <Text variant="heading" style={{ color: colors.like, fontWeight: "800" }}>
              J&apos;AIME
            </Text>
          </Animated.View>
          <Animated.View
            style={[styles.stamp, { right: 24, borderColor: "#FFFFFF", opacity: passOpacity, transform: [{ rotate: "14deg" }] }]}
            pointerEvents="none"
          >
            <Text variant="heading" style={{ color: "#FFFFFF", fontWeight: "800" }}>
              PASSER
            </Text>
          </Animated.View>
        </Animated.View>
      ) : null}
    </View>
  );
});

const styles = StyleSheet.create({
  stamp: { position: "absolute", top: 40, borderWidth: 3, borderRadius: 10, paddingHorizontal: 12, paddingVertical: 4 }
});
