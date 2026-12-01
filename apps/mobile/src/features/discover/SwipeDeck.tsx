import React, { useEffect, useMemo, useRef } from "react";
import { Animated, PanResponder, Platform, StyleSheet, View, useWindowDimensions } from "react-native";
import type { ProfileCard } from "../../api/types";
import { useStyles } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Text } from "../../ui";
import { ProfileCardView } from "./ProfileCardView";

export type SwipeDirection = "like" | "pass";

type Props = {
  profiles: ProfileCard[];
  onSwipe: (profile: ProfileCard, direction: SwipeDirection) => void;
  onOpen: (profile: ProfileCard) => void;
  sharedSlugs: Set<string>;
};

export type SwipeDeckHandle = { swipe: (direction: SwipeDirection) => void };

const useNative = Platform.OS !== "web";

/**
 * Card stack with drag-to-decide. Buttons below the deck trigger the same
 * animation through the imperative handle, so gestures are optional
 * (accessibility, web, one-handed use).
 */
export const SwipeDeck = React.forwardRef<SwipeDeckHandle, Props>(function SwipeDeck(
  { profiles, onSwipe, onOpen, sharedSlugs },
  ref
) {
  const styles = useStyles(makeStyles);
  const { width } = useWindowDimensions();
  const threshold = Math.min(140, width * 0.28);
  const position = useRef(new Animated.ValueXY()).current;
  const busy = useRef(false);
  const top = profiles[0];
  const latest = useRef({ top, onSwipe });
  latest.current = { top, onSwipe };

  useEffect(() => {
    position.setValue({ x: 0, y: 0 });
    busy.current = false;
  }, [top?.userId, position]);

  const fling = (direction: SwipeDirection) => {
    const current = latest.current.top;
    if (!current || busy.current) return;
    busy.current = true;
    Animated.timing(position, {
      toValue: { x: (direction === "like" ? 1 : -1) * width * 1.4, y: 40 },
      duration: 240,
      useNativeDriver: useNative
    }).start(() => latest.current.onSwipe(current, direction));
  };

  React.useImperativeHandle(ref, () => ({ swipe: fling }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: (_, g) => position.setValue({ x: g.dx, y: g.dy * 0.2 }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > threshold || g.vx > 1.2) {
            fling("like");
          } else if (g.dx < -threshold || g.vx < -1.2) {
            fling("pass");
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: useNative }).start();
          }
        },
        onPanResponderTerminate: () =>
          Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: useNative }).start()
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [threshold]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [0, threshold], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({
    inputRange: [-threshold, 0],
    outputRange: [1, 0],
    extrapolate: "clamp"
  });
  const nextScale = position.x.interpolate({
    inputRange: [-width, 0, width],
    outputRange: [1, 0.95, 1],
    extrapolate: "clamp"
  });

  const next = profiles[1];
  return (
    <View style={styles.deck}>
      {next ? (
        <Animated.View key={next.userId} style={[styles.layer, { transform: [{ scale: nextScale }] }]}>
          <ProfileCardView profile={next} sharedSlugs={sharedSlugs} />
        </Animated.View>
      ) : null}
      {top ? (
        <Animated.View
          key={top.userId}
          {...responder.panHandlers}
          style={[styles.layer, { transform: [...position.getTranslateTransform(), { rotate }] }]}
        >
          <ProfileCardView onOpen={() => onOpen(top)} profile={top} sharedSlugs={sharedSlugs} />
          <Animated.View pointerEvents="none" style={[styles.stamp, styles.likeStamp, { opacity: likeOpacity }]}>
            <Text style={styles.likeText} variant="title">
              J’AIME
            </Text>
          </Animated.View>
          <Animated.View pointerEvents="none" style={[styles.stamp, styles.passStamp, { opacity: passOpacity }]}>
            <Text style={styles.passText} variant="title">
              PASSER
            </Text>
          </Animated.View>
        </Animated.View>
      ) : null}
    </View>
  );
});

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    deck: { flex: 1 },
    layer: { ...StyleSheet.absoluteFillObject },
    stamp: {
      position: "absolute",
      top: 40,
      paddingHorizontal: 14,
      paddingVertical: 6,
      borderWidth: 3,
      borderRadius: 12
    },
    likeStamp: { left: 24, borderColor: t.colors.success, transform: [{ rotate: "-14deg" }] },
    passStamp: { right: 24, borderColor: "#FFFFFF", transform: [{ rotate: "14deg" }] },
    likeText: { color: t.colors.success },
    passText: { color: "#FFFFFF" }
  });
