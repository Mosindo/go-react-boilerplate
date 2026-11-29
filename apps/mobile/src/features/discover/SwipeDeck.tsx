import React, { forwardRef, useImperativeHandle, useMemo, useRef } from "react";
import { AccessibilityInfo, Animated, PanResponder, StyleSheet, useWindowDimensions, View } from "react-native";
import type { Decision, ProfileCard } from "../../api/types";
import { useTheme } from "../../theme";
import { Text } from "../../ui";
import { ProfileCardView } from "./ProfileCardView";

export type SwipeDeckHandle = { swipe: (decision: Decision) => void };

type Props = {
  cards: ProfileCard[];
  onDecide: (card: ProfileCard, decision: Decision) => void;
  onInfo: (card: ProfileCard) => void;
};

/**
 * Two-card stack with drag-to-decide. Swiping is optional: the like/pass
 * buttons call swipe() and screen readers announce the decision.
 */
export const SwipeDeck = forwardRef<SwipeDeckHandle, Props>(function SwipeDeck({ cards, onDecide, onInfo }, ref) {
  const { width } = useWindowDimensions();
  const { colors, radii } = useTheme();
  const position = useRef(new Animated.ValueXY()).current;
  const animating = useRef(false);
  const top = cards[0];
  const next = cards[1];
  const threshold = Math.min(140, width * 0.28);

  const latest = useRef({ top, onDecide });
  latest.current = { top, onDecide };

  const finish = (decision: Decision) => {
    const card = latest.current.top;
    if (!card || animating.current) return;
    animating.current = true;
    const toX = (decision === "like" ? 1 : -1) * (width + 120);
    Animated.timing(position, { toValue: { x: toX, y: 40 }, duration: 220, useNativeDriver: false }).start(() => {
      position.setValue({ x: 0, y: 0 });
      animating.current = false;
      latest.current.onDecide(card, decision);
      AccessibilityInfo.announceForAccessibility(decision === "like" ? `Vous aimez ${card.firstName}` : `Profil passé`);
    });
  };

  useImperativeHandle(ref, () => ({ swipe: finish }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_e, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_e, g) => {
          if (g.dx > threshold || g.vx > 1.2) finish("like");
          else if (g.dx < -threshold || g.vx < -1.2) finish("pass");
          else Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
        },
        onPanResponderTerminate: () =>
          Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start()
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [position, threshold]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [0, threshold], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-threshold, 0], outputRange: [1, 0], extrapolate: "clamp" });
  const nextScale = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: [1, 0.95, 1], extrapolate: "clamp" });

  return (
    <View style={styles.deck}>
      {next ? (
        <Animated.View key={next.userId} style={[styles.layer, { transform: [{ scale: nextScale }] }]} pointerEvents="none">
          <ProfileCardView card={next} />
        </Animated.View>
      ) : null}
      {top ? (
        <Animated.View
          key={top.userId}
          testID="discover-card"
          style={[styles.layer, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
          {...responder.panHandlers}
        >
          <ProfileCardView card={top} onInfo={() => onInfo(top)} />
          <Animated.View style={[styles.stamp, styles.stampLike, { opacity: likeOpacity, borderColor: colors.like, borderRadius: radii.sm }]} pointerEvents="none">
            <Text variant="heading" style={{ color: colors.like }}>
              J’AIME
            </Text>
          </Animated.View>
          <Animated.View style={[styles.stamp, styles.stampPass, { opacity: passOpacity, borderColor: "#FFFFFF", borderRadius: radii.sm }]} pointerEvents="none">
            <Text variant="heading" style={{ color: "#FFFFFF" }}>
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
  layer: { ...StyleSheet.absoluteFillObject },
  stamp: { position: "absolute", top: 36, borderWidth: 3, paddingHorizontal: 12, paddingVertical: 4, backgroundColor: "rgba(0,0,0,0.15)" },
  stampLike: { left: 24, transform: [{ rotate: "-14deg" }] },
  stampPass: { right: 24, transform: [{ rotate: "14deg" }] }
});
