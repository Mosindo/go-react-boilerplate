import React, { forwardRef, useCallback, useEffect, useImperativeHandle, useMemo, useRef } from "react";
import { Animated, PanResponder, Pressable, StyleSheet, View, useWindowDimensions } from "react-native";
import type { PublicProfile, SwipeAction } from "../../api/types";
import { useTheme } from "../../theme";
import { Badge, Text } from "../../shared/ui";
import { formatDistance } from "../../utils/format";
import { PhotoPager } from "./PhotoPager";

export type SwipeCardHandle = { swipe: (action: SwipeAction) => void };

type SwipeCardProps = {
  profile: PublicProfile;
  onSwiped: (action: SwipeAction) => void;
  onOpen: () => void;
  testID?: string;
};

const SWIPE_THRESHOLD = 110;

export const SwipeCard = forwardRef<SwipeCardHandle, SwipeCardProps>(function SwipeCard({ profile, onSwiped, onOpen, testID = "discover-card" }, ref) {
  const { colors, radii, spacing } = useTheme();
  const { width } = useWindowDimensions();
  const position = useRef(new Animated.ValueXY()).current;
  const done = useRef(false);
  const onSwipedRef = useRef(onSwiped);

  useEffect(() => {
    onSwipedRef.current = onSwiped;
  }, [onSwiped]);

  const fling = useCallback(
    (action: SwipeAction) => {
      if (done.current) {
        return;
      }
      done.current = true;
      const direction = action === "like" ? 1 : -1;
      Animated.timing(position, {
        toValue: { x: direction * (width + 120), y: 30 },
        duration: 240,
        useNativeDriver: false
      }).start(() => onSwipedRef.current(action));
    },
    [position, width]
  );

  useImperativeHandle(ref, () => ({ swipe: fling }), [fling]);

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_event, gesture) => Math.abs(gesture.dx) > 8 && Math.abs(gesture.dx) > Math.abs(gesture.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_event, gesture) => {
          if (gesture.dx > SWIPE_THRESHOLD) {
            fling("like");
          } else if (gesture.dx < -SWIPE_THRESHOLD) {
            fling("pass");
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        },
        onPanResponderTerminate: () => {
          Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start();
        }
      }),
    [fling, position]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [0, SWIPE_THRESHOLD], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-SWIPE_THRESHOLD, 0], outputRange: [1, 0], extrapolate: "clamp" });
  const distance = formatDistance(profile.distanceKm);
  const shared = new Set(profile.sharedInterestIds);
  const sharedInterests = profile.interests.filter((interest) => shared.has(interest.id));

  return (
    <Animated.View
      {...responder.panHandlers}
      testID={testID}
      style={[
        styles.card,
        {
          borderRadius: radii.xl,
          backgroundColor: colors.surface,
          shadowColor: colors.shadow,
          transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }]
        }
      ]}
    >
      <PhotoPager photos={profile.photos} name={profile.firstName} style={StyleSheet.absoluteFillObject} radius={radii.xl} />
      <Animated.View style={[styles.stamp, styles.stampLike, { opacity: likeOpacity, borderColor: colors.success }]} pointerEvents="none">
        <Text variant="heading" style={{ color: colors.success }}>
          LIKE
        </Text>
      </Animated.View>
      <Animated.View style={[styles.stamp, styles.stampPass, { opacity: passOpacity, borderColor: colors.onAccent }]} pointerEvents="none">
        <Text variant="heading" style={{ color: "#FFFFFF" }}>
          PASS
        </Text>
      </Animated.View>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`View ${profile.firstName}'s full profile`}
        onPress={onOpen}
        style={[styles.info, { padding: spacing.lg, borderBottomLeftRadius: radii.xl, borderBottomRightRadius: radii.xl }]}
      >
        <View style={styles.nameRow}>
          <Text variant="title" style={styles.light}>
            {profile.firstName}, {profile.age}
          </Text>
          {profile.isDemo ? <Badge label="Demo" tone="neutral" /> : null}
        </View>
        <Text style={styles.lightMuted}>{[profile.city, distance].filter(Boolean).join(" · ") || " "}</Text>
        {sharedInterests.length > 0 ? (
          <Text variant="label" style={[styles.light, { marginTop: spacing.xs }]} numberOfLines={1}>
            ✦ You both like {sharedInterests.map((interest) => interest.label).join(", ")}
          </Text>
        ) : profile.bio ? (
          <Text style={[styles.lightMuted, { marginTop: spacing.xs }]} numberOfLines={2}>
            {profile.bio}
          </Text>
        ) : null}
        <Text variant="caption" style={[styles.lightMuted, { marginTop: spacing.xs }]}>
          Tap for full profile
        </Text>
      </Pressable>
    </Animated.View>
  );
});

const styles = StyleSheet.create({
  card: {
    ...StyleSheet.absoluteFillObject,
    overflow: "hidden",
    shadowOpacity: 0.16,
    shadowRadius: 24,
    shadowOffset: { width: 0, height: 12 },
    elevation: 6
  },
  info: { position: "absolute", left: 0, right: 0, bottom: 0, backgroundColor: "rgba(20, 14, 11, 0.55)" },
  nameRow: { flexDirection: "row", alignItems: "center", gap: 8 },
  light: { color: "#FFFFFF" },
  lightMuted: { color: "rgba(255,255,255,0.82)" },
  stamp: { position: "absolute", top: 40, borderWidth: 3, borderRadius: 10, paddingHorizontal: 12, paddingVertical: 4, zIndex: 3 },
  stampLike: { left: 24, transform: [{ rotate: "-12deg" }] },
  stampPass: { right: 24, transform: [{ rotate: "12deg" }] }
});
