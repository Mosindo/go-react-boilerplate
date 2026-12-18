import React, { forwardRef, useImperativeHandle, useMemo, useRef } from "react";
import { Animated, PanResponder, StyleSheet, View, useWindowDimensions } from "react-native";
import type { ProfileCard, SwipeAction } from "../../api/types";
import { PhotoCarousel } from "../../components/PhotoCarousel";
import { Chip, Text, colors, radii, spacing } from "../../shared/ui";
import { formatDistance } from "../../utils/format";

export type SwipeCardHandle = { swipe: (action: SwipeAction) => void };

type Props = {
  profile: ProfileCard;
  sharedInterestIds: Set<number>;
  onDecision: (action: SwipeAction) => void;
};

const THRESHOLD = 110;

export const SwipeCard = forwardRef<SwipeCardHandle, Props>(function SwipeCard({ profile, sharedInterestIds, onDecision }, ref) {
  const { width } = useWindowDimensions();
  const position = useRef(new Animated.ValueXY()).current;
  const decided = useRef(false);

  const throwOut = (action: SwipeAction) => {
    if (decided.current) return;
    decided.current = true;
    Animated.timing(position, {
      toValue: { x: (action === "like" ? 1 : -1) * (width + 200), y: 40 },
      duration: 220,
      useNativeDriver: false
    }).start(() => onDecision(action));
  };

  useImperativeHandle(ref, () => ({ swipe: throwOut }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > THRESHOLD) throwOut("like");
          else if (g.dx < -THRESHOLD) throwOut("pass");
          else Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 5, useNativeDriver: false }).start();
        },
        onPanResponderTerminate: () => {
          Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start();
        }
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [position, width]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [20, THRESHOLD], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-THRESHOLD, -20], outputRange: [1, 0], extrapolate: "clamp" });
  const distance = formatDistance(profile.distanceKm);
  const shared = profile.interests.filter((i) => sharedInterestIds.has(i.id));
  const highlights = [...shared, ...profile.interests.filter((i) => !sharedInterestIds.has(i.id))].slice(0, 3);

  return (
    <Animated.View
      accessibilityHint="Balayez vers la droite pour aimer, vers la gauche pour passer, ou utilisez les boutons."
      accessibilityLabel={`${profile.firstName}, ${profile.age} ans${distance ? `, ${distance}` : ""}`}
      style={[styles.card, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
      testID="swipe-card"
      {...responder.panHandlers}
    >
      <PhotoCarousel name={profile.firstName} photos={profile.photos} style={StyleSheet.absoluteFill}>
        <Animated.View pointerEvents="none" style={[styles.stamp, styles.likeStamp, { opacity: likeOpacity }]}>
          <Text style={{ color: colors.success }} variant="heading">
            J’AIME
          </Text>
        </Animated.View>
        <Animated.View pointerEvents="none" style={[styles.stamp, styles.passStamp, { opacity: passOpacity }]}>
          <Text style={{ color: colors.textMuted }} variant="heading">
            PASSER
          </Text>
        </Animated.View>
        <View pointerEvents="none" style={styles.info}>
          <Text style={styles.shadowText} variant="title">
            {profile.firstName}, {profile.age}
            {profile.isDemo ? "  · Démo" : ""}
          </Text>
          {profile.jobTitle || profile.city || distance ? (
            <Text style={styles.shadowText} variant="caption">
              {[profile.jobTitle, profile.city, distance].filter(Boolean).join(" · ")}
            </Text>
          ) : null}
          {highlights.length ? (
            <View style={styles.chips}>
              {highlights.map((i) => (
                <Chip highlighted={sharedInterestIds.has(i.id)} key={i.id} label={i.label} />
              ))}
            </View>
          ) : null}
        </View>
      </PhotoCarousel>
    </Animated.View>
  );
});

const styles = StyleSheet.create({
  card: {
    ...StyleSheet.absoluteFillObject,
    borderRadius: radii.xl,
    overflow: "hidden",
    backgroundColor: colors.surface
  },
  info: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    padding: spacing.xl,
    paddingTop: spacing.xl,
    gap: spacing.xs,
    zIndex: 2,
    experimental_backgroundImage: "linear-gradient(to bottom, rgba(18,14,20,0) 0%, rgba(18,14,20,0.92) 70%)",
    backgroundColor: "rgba(18,14,20,0.35)"
  },
  shadowText: {
    color: colors.white,
    textShadowColor: "rgba(0,0,0,0.6)",
    textShadowRadius: 6
  },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs, marginTop: spacing.xs },
  stamp: {
    position: "absolute",
    top: spacing.xxxl,
    zIndex: 3,
    borderWidth: 3,
    borderRadius: radii.sm,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs
  },
  likeStamp: { left: spacing.xl, borderColor: colors.success, transform: [{ rotate: "-12deg" }] },
  passStamp: { right: spacing.xl, borderColor: colors.textMuted, transform: [{ rotate: "12deg" }] }
});
