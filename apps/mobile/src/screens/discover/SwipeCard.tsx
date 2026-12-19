import React, { forwardRef, useImperativeHandle, useMemo, useRef } from "react";
import { Animated, PanResponder, StyleSheet, View, useWindowDimensions } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { ProfileCard, SwipeDirection } from "../../api/types";
import { PhotoCarousel } from "../../components/PhotoCarousel";
import { formatDistance } from "../../lib/format";
import { radii, shadow, spacing } from "../../theme";
import { Chip, IconButton, Text } from "../../ui";

export type SwipeCardHandle = { swipe: (direction: SwipeDirection) => void };

type Props = {
  card: ProfileCard;
  onSwiped: (direction: SwipeDirection) => void;
  onOpen: () => void;
  active: boolean;
};

const THRESHOLD = 110;

export const SwipeCard = forwardRef<SwipeCardHandle, Props>(function SwipeCard(
  { card, onSwiped, onOpen, active },
  ref
) {
  const { width } = useWindowDimensions();
  const position = useRef(new Animated.ValueXY()).current;
  const leaving = useRef(false);

  const fling = (direction: SwipeDirection) => {
    if (leaving.current) return;
    leaving.current = true;
    Animated.timing(position, {
      toValue: { x: (direction === "like" ? 1 : -1) * (width + 200), y: 40 },
      duration: 240,
      useNativeDriver: false
    }).start(() => onSwiped(direction));
  };

  useImperativeHandle(ref, () => ({ swipe: fling }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => active && Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > THRESHOLD || g.vx > 0.8) fling("like");
          else if (g.dx < -THRESHOLD || g.vx < -0.8) fling("pass");
          else Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
        },
        onPanResponderTerminate: () =>
          Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start()
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [active]
  );

  const rotate = position.x.interpolate({ inputRange: [-300, 0, 300], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({
    inputRange: [20, THRESHOLD],
    outputRange: [0, 1],
    extrapolate: "clamp"
  });
  const passOpacity = position.x.interpolate({
    inputRange: [-THRESHOLD, -20],
    outputRange: [1, 0],
    extrapolate: "clamp"
  });
  const distance = formatDistance(card.distanceKm);

  return (
    <Animated.View
      {...responder.panHandlers}
      testID={`card-${card.firstName}`}
      style={[styles.card, shadow, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
    >
      <PhotoCarousel photos={card.photos} name={card.firstName} style={StyleSheet.absoluteFillObject}>
        <Animated.View style={[styles.stamp, styles.likeStamp, { opacity: likeOpacity }]} pointerEvents="none">
          <Text variant="heading" style={styles.stampText}>
            J&apos;AIME
          </Text>
        </Animated.View>
        <Animated.View style={[styles.stamp, styles.passStamp, { opacity: passOpacity }]} pointerEvents="none">
          <Text variant="heading" style={styles.stampText}>
            PASSER
          </Text>
        </Animated.View>
        <View style={styles.info} pointerEvents="box-none">
          <View style={styles.infoText} pointerEvents="none">
            <View style={styles.nameRow}>
              <Text variant="title" tone="inverse">
                {card.firstName}, {card.age}
              </Text>
              {card.isDemo ? <Chip label="Démo" highlighted /> : null}
            </View>
            {card.jobTitle ? (
              <Text tone="inverse" numberOfLines={1}>
                {card.jobTitle}
              </Text>
            ) : null}
            <View style={styles.metaRow}>
              {card.recentlyActive ? (
                <View style={styles.meta}>
                  <View style={styles.dot} />
                  <Text variant="caption" tone="inverse">
                    Actif·ve récemment
                  </Text>
                </View>
              ) : null}
              {distance ? (
                <View style={styles.meta}>
                  <Ionicons name="navigate" size={13} color="#FFFFFF" />
                  <Text variant="caption" tone="inverse">
                    {distance}
                  </Text>
                </View>
              ) : null}
            </View>
            {card.interests.length > 0 ? (
              <View style={styles.chips}>
                {card.interests.slice(0, 3).map((i) => (
                  <View key={i.id} style={[styles.miniChip, i.shared ? styles.sharedChip : null]}>
                    <Text variant="caption" tone="inverse" bold={i.shared}>
                      {i.label}
                    </Text>
                  </View>
                ))}
              </View>
            ) : null}
          </View>
          <IconButton
            icon="information-circle"
            label={`Voir le profil de ${card.firstName}`}
            color="#FFFFFF"
            size={44}
            onPress={onOpen}
            testID="card-open-profile"
          />
        </View>
      </PhotoCarousel>
    </Animated.View>
  );
});

const styles = StyleSheet.create({
  card: { ...StyleSheet.absoluteFillObject, borderRadius: radii.xl, overflow: "hidden" },
  info: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    paddingHorizontal: spacing.lg,
    paddingTop: spacing.xxxl,
    paddingBottom: spacing.lg,
    flexDirection: "row",
    alignItems: "flex-end",
    backgroundColor: "rgba(15, 8, 12, 0.48)",
    zIndex: 3
  },
  infoText: { flex: 1, gap: 4 },
  nameRow: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  metaRow: { flexDirection: "row", gap: spacing.sm, flexWrap: "wrap" },
  meta: { flexDirection: "row", alignItems: "center", gap: 4 },
  dot: { width: 8, height: 8, borderRadius: 4, backgroundColor: "#6CC59C" },
  chips: { flexDirection: "row", gap: 6, flexWrap: "wrap", marginTop: 4 },
  miniChip: {
    paddingHorizontal: 10,
    paddingVertical: 3,
    borderRadius: radii.pill,
    backgroundColor: "rgba(255,255,255,0.18)"
  },
  sharedChip: { backgroundColor: "rgba(232, 137, 58, 0.75)" },
  stamp: {
    position: "absolute",
    top: 40,
    paddingHorizontal: 14,
    paddingVertical: 6,
    borderWidth: 3,
    borderRadius: 10,
    zIndex: 4
  },
  likeStamp: { left: 24, borderColor: "#F4AE6B", transform: [{ rotate: "-14deg" }] },
  passStamp: { right: 24, borderColor: "#FFFFFF", transform: [{ rotate: "14deg" }] },
  stampText: { color: "#FFFFFF", letterSpacing: 2 }
});
