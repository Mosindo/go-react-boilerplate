import React, { useImperativeHandle, useMemo, useRef, forwardRef } from "react";
import { Animated, PanResponder, Pressable, StyleSheet, View, useWindowDimensions } from "react-native";
import type { ProfileCard, SwipeAction } from "../api/types";
import { distanceLabel } from "../lib/format";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "../ui";
import { PhotoCarousel } from "./PhotoCarousel";

export type SwipeCardHandle = {
  swipe: (action: SwipeAction) => void;
};

type Props = {
  card: ProfileCard;
  onSwiped: (action: SwipeAction) => void;
  onOpen: () => void;
};

const SWIPE_THRESHOLD = 110;

/** Draggable profile card. Buttons trigger the same animation via the ref. */
export const SwipeCard = forwardRef<SwipeCardHandle, Props>(function SwipeCard({ card, onSwiped, onOpen }, ref) {
  const t = useTheme();
  const { width } = useWindowDimensions();
  const position = useRef(new Animated.ValueXY()).current;
  const done = useRef(false);

  const fling = (action: SwipeAction) => {
    if (done.current) {
      return;
    }
    done.current = true;
    Animated.timing(position, {
      toValue: { x: (action === "like" ? 1 : -1) * width * 1.4, y: 40 },
      duration: 240,
      useNativeDriver: true
    }).start(() => onSwiped(action));
  };

  useImperativeHandle(ref, () => ({ swipe: fling }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > SWIPE_THRESHOLD) {
            fling("like");
          } else if (g.dx < -SWIPE_THRESHOLD) {
            fling("pass");
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        }
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [position, width]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [20, SWIPE_THRESHOLD], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-SWIPE_THRESHOLD, -20], outputRange: [1, 0], extrapolate: "clamp" });
  const distance = distanceLabel(card.distanceKm);

  return (
    <Animated.View
      {...responder.panHandlers}
      style={[StyleSheet.absoluteFill, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
      testID="swipe-card"
    >
      <PhotoCarousel photos={card.photos} name={card.firstName} style={[StyleSheet.absoluteFill, { borderRadius: t.radii.xl }, t.shadow]}>
        <View style={styles.gradient} pointerEvents="none" />
        <Animated.View style={[styles.stamp, { left: 20, borderColor: t.colors.like, opacity: likeOpacity }]} pointerEvents="none">
          <Text variant="title" style={{ color: t.colors.like }}>
            LIKE
          </Text>
        </Animated.View>
        <Animated.View style={[styles.stamp, { right: 20, borderColor: "#FFFFFF", opacity: passOpacity }]} pointerEvents="none">
          <Text variant="title" style={{ color: "#FFFFFF" }}>
            PASS
          </Text>
        </Animated.View>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Open ${card.firstName}'s full profile`}
          onPress={onOpen}
          style={styles.info}
          testID="swipe-card-info"
        >
          <Text variant="title" style={styles.light}>
            {card.firstName}, {card.age}
          </Text>
          {card.jobTitle || card.city || distance ? (
            <Text style={styles.lightMuted} numberOfLines={1}>
              {[card.jobTitle, card.city, distance].filter(Boolean).join(" · ")}
            </Text>
          ) : null}
          {card.sharedInterestIds.length > 0 ? (
            <Text variant="label" style={[styles.light, { marginTop: 6 }]}>
              {card.sharedInterestIds.length} interest{card.sharedInterestIds.length > 1 ? "s" : ""} in common
            </Text>
          ) : null}
        </Pressable>
      </PhotoCarousel>
    </Animated.View>
  );
});

const styles = StyleSheet.create({
  gradient: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    height: "45%",
    backgroundColor: "rgba(16, 10, 13, 0.45)"
  },
  stamp: {
    position: "absolute",
    top: 36,
    borderWidth: 3,
    borderRadius: 10,
    paddingHorizontal: 12,
    paddingVertical: 2
  },
  info: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    padding: 20,
    gap: 2
  },
  light: {
    color: "#FFFFFF"
  },
  lightMuted: {
    color: "rgba(255,255,255,0.85)"
  }
});
