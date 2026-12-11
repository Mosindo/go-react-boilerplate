import React, { forwardRef, useImperativeHandle, useMemo, useRef } from "react";
import { Animated, PanResponder, Pressable, StyleSheet, View, useWindowDimensions } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { LinearGradient } from "expo-linear-gradient";
import type { PublicProfile, SwipeAction } from "../../api/types";
import { Text, colors, radii, shadows, spacing } from "../../shared/ui";
import { PhotoCarousel, distanceLabel } from "../profile/ProfileDetails";

export type SwipeCardHandle = {
  swipe: (action: SwipeAction) => void;
};

type SwipeCardProps = {
  profile: PublicProfile;
  onSwiped: (action: SwipeAction) => void;
  onOpenProfile: () => void;
};

const SWIPE_THRESHOLD = 110;

/** Draggable profile card: drag right to like, left to pass, or use the buttons. */
export const SwipeCard = forwardRef<SwipeCardHandle, SwipeCardProps>(function SwipeCard({ onOpenProfile, onSwiped, profile }, ref) {
  const { width } = useWindowDimensions();
  const position = useRef(new Animated.ValueXY()).current;
  const swiping = useRef(false);

  const fling = (action: SwipeAction, velocity = 0) => {
    if (swiping.current) {
      return;
    }
    swiping.current = true;
    const direction = action === "like" ? 1 : -1;
    Animated.timing(position, {
      toValue: { x: direction * (width + 200), y: 40 },
      duration: Math.max(160, 260 - Math.abs(velocity) * 40),
      useNativeDriver: false
    }).start(() => onSwiped(action));
  };

  useImperativeHandle(ref, () => ({ swipe: (action: SwipeAction) => fling(action) }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > SWIPE_THRESHOLD || g.vx > 1.2) {
            fling("like", g.vx);
          } else if (g.dx < -SWIPE_THRESHOLD || g.vx < -1.2) {
            fling("pass", g.vx);
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        }
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [width]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-14deg", "0deg", "14deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [20, SWIPE_THRESHOLD], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-SWIPE_THRESHOLD, -20], outputRange: [1, 0], extrapolate: "clamp" });
  const distance = distanceLabel(profile.distanceKm);
  const shared = profile.interests.filter((i) => i.shared);

  return (
    <Animated.View
      {...responder.panHandlers}
      style={[styles.card, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
      testID="swipe-card"
    >
      <PhotoCarousel fill photos={profile.photos} rounded={false} />
      <Animated.View pointerEvents="none" style={[styles.stamp, styles.stampLike, { opacity: likeOpacity }]}>
        <Text style={styles.stampLikeText} weight="bold">
          J’AIME
        </Text>
      </Animated.View>
      <Animated.View pointerEvents="none" style={[styles.stamp, styles.stampPass, { opacity: passOpacity }]}>
        <Text style={styles.stampPassText} weight="bold">
          PASSER
        </Text>
      </Animated.View>
      <Pressable accessibilityHint="Ouvre le profil complet" accessibilityRole="button" onPress={onOpenProfile} style={styles.info} testID="swipe-card-info">
        <LinearGradient colors={["rgba(10, 6, 14, 0)", "rgba(10, 6, 14, 0.55)", "rgba(10, 6, 14, 0.92)"]} locations={[0, 0.45, 1]} style={StyleSheet.absoluteFill} />
        <View style={styles.infoContent}>
          <View style={styles.nameRow}>
            <Text style={styles.name} variant="heading" weight="bold">
              {profile.firstName}, {profile.age}
            </Text>
            <Ionicons color={colors.text} name="information-circle-outline" size={24} />
          </View>
          {profile.jobTitle ? <Text style={styles.line}>{profile.jobTitle}</Text> : null}
          {distance ? (
            <Text style={styles.line} variant="caption">
              {distance}
            </Text>
          ) : null}
          {shared.length > 0 ? (
            <Text style={styles.shared} variant="caption" weight="bold">
              {shared.length === 1 ? `1 intérêt en commun : ${shared[0].label}` : `${shared.length} intérêts en commun`}
            </Text>
          ) : null}
          {profile.isDemo ? (
            <Text style={styles.line} variant="caption">
              Profil de démonstration
            </Text>
          ) : null}
        </View>
      </Pressable>
    </Animated.View>
  );
});

const styles = StyleSheet.create({
  card: {
    ...StyleSheet.absoluteFillObject,
    borderRadius: radii.xl,
    overflow: "hidden",
    backgroundColor: colors.surface,
    borderWidth: 1,
    borderColor: colors.border,
    ...shadows.floating
  },
  info: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    minHeight: 220,
    justifyContent: "flex-end"
  },
  infoContent: {
    padding: spacing.lg,
    gap: 2
  },
  nameRow: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between"
  },
  name: {
    fontSize: 26,
    lineHeight: 32
  },
  line: {
    color: colors.text,
    opacity: 0.9
  },
  shared: {
    color: colors.secondary,
    marginTop: spacing.xxs
  },
  stamp: {
    position: "absolute",
    top: spacing.xxl,
    borderWidth: 3,
    borderRadius: radii.sm,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xxs
  },
  stampLike: {
    left: spacing.xl,
    borderColor: colors.like,
    transform: [{ rotate: "-12deg" }]
  },
  stampPass: {
    right: spacing.xl,
    borderColor: colors.pass,
    transform: [{ rotate: "12deg" }]
  },
  stampLikeText: {
    color: colors.like,
    fontSize: 28,
    lineHeight: 34,
    letterSpacing: 2
  },
  stampPassText: {
    color: colors.pass,
    fontSize: 28,
    lineHeight: 34,
    letterSpacing: 2
  }
});
