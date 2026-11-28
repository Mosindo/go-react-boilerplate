import React, { forwardRef, useImperativeHandle, useMemo, useRef, useState } from "react";
import { Animated, Image, PanResponder, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { resolveMediaUrl } from "../../api/client";
import type { ProfileCard } from "../../api/types";
import { Text, colors, radii, shadows, spacing } from "../../ui";
import { formatDistance } from "../../utils/format";
import { decideSwipe, rotationFor, stampOpacity } from "../../utils/swipe";

export type SwipeCardHandle = {
  swipe: (direction: "like" | "pass") => void;
};

type SwipeCardProps = {
  profile: ProfileCard;
  width: number;
  height: number;
  onSwiped: (direction: "like" | "pass") => void;
  onOpenProfile: () => void;
};

/**
 * Draggable profile card. Gestures are optional: every action is also
 * reachable through the buttons below the deck (accessibility).
 */
export const SwipeCard = forwardRef<SwipeCardHandle, SwipeCardProps>(function SwipeCard({ profile, width, height, onSwiped, onOpenProfile }, ref) {
  const position = useRef(new Animated.ValueXY()).current;
  const [photoIndex, setPhotoIndex] = useState(0);
  const dx = useRef(0);
  const committed = useRef(false);

  const flyOut = (direction: "like" | "pass", velocity = 0) => {
    if (committed.current) return;
    committed.current = true;
    const toX = (direction === "like" ? 1 : -1) * width * 1.5;
    Animated.timing(position, {
      toValue: { x: toX, y: 40 },
      duration: Math.max(160, 280 - Math.abs(velocity) * 60),
      useNativeDriver: true
    }).start(() => onSwiped(direction));
  };

  useImperativeHandle(ref, () => ({ swipe: (direction) => flyOut(direction) }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: (_, g) => {
          dx.current = g.dx;
          position.setValue({ x: g.dx, y: g.dy * 0.2 });
        },
        onPanResponderRelease: (_, g) => {
          const decision = decideSwipe(g.dx, g.vx, width);
          if (decision) flyOut(decision, g.vx);
          else Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: true }).start();
        },
        onPanResponderTerminate: () => {
          Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: true }).start();
        }
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [width]
  );

  const rotate = position.x.interpolate({
    inputRange: [-width, 0, width],
    outputRange: [`${rotationFor(-width, width)}deg`, "0deg", `${rotationFor(width, width)}deg`],
    extrapolate: "clamp"
  });
  const likeOpacity = position.x.interpolate({
    inputRange: [0, width * 0.28],
    outputRange: [stampOpacity(0, width, "like"), 1],
    extrapolate: "clamp"
  });
  const passOpacity = position.x.interpolate({
    inputRange: [-width * 0.28, 0],
    outputRange: [1, stampOpacity(0, width, "pass")],
    extrapolate: "clamp"
  });

  const photo = profile.photos[photoIndex];
  const distance = formatDistance(profile.distanceKm);

  return (
    <Animated.View
      {...responder.panHandlers}
      testID="swipe-card"
      accessibilityLabel={`${profile.firstName}, ${profile.age} ans`}
      style={[styles.card, { width, height, transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
    >
      {photo ? <Image source={{ uri: resolveMediaUrl(photo.url) }} style={styles.photo} /> : <View style={styles.photo} />}
      {profile.photos.length > 1 ? (
        <>
          <View style={styles.dots}>
            {profile.photos.map((p, i) => (
              <View key={p.id} style={[styles.dot, i === photoIndex ? styles.dotActive : null]} />
            ))}
          </View>
          <Pressable
            accessibilityLabel="Photo précédente"
            style={[styles.tapZone, { left: 0 }]}
            onPress={() => setPhotoIndex((i) => Math.max(0, i - 1))}
          />
          <Pressable
            accessibilityLabel="Photo suivante"
            style={[styles.tapZone, { right: 0 }]}
            onPress={() => setPhotoIndex((i) => Math.min(profile.photos.length - 1, i + 1))}
          />
        </>
      ) : null}

      <Animated.View style={[styles.stamp, styles.likeStamp, { opacity: likeOpacity }]} pointerEvents="none">
        <Text variant="title" tone="primary">
          J’AIME
        </Text>
      </Animated.View>
      <Animated.View style={[styles.stamp, styles.passStamp, { opacity: passOpacity }]} pointerEvents="none">
        <Text variant="title" style={{ color: colors.pass }}>
          PASSER
        </Text>
      </Animated.View>

      <Pressable style={styles.info} onPress={onOpenProfile} accessibilityRole="button" accessibilityLabel={`Voir le profil de ${profile.firstName}`}>
        <View style={styles.nameRow}>
          <Text variant="title" style={styles.shadowText} testID="swipe-card-name">
            {profile.firstName}, {profile.age}
          </Text>
          <Ionicons name="information-circle-outline" size={26} color={colors.white} />
        </View>
        {profile.isDemo ? (
          <Text variant="overline" tone="accent">
            Profil de démonstration
          </Text>
        ) : null}
        <View style={styles.meta}>
          {profile.jobTitle ? <Text style={styles.metaText}>{profile.jobTitle}</Text> : null}
          {distance ? <Text style={styles.metaText}>{distance}</Text> : null}
        </View>
        {profile.interests.length > 0 ? (
          <View style={styles.chips}>
            {profile.interests.slice(0, 4).map((interest) => (
              <View key={interest.id} style={[styles.chip, interest.shared ? styles.chipShared : null]}>
                <Text variant="caption" style={{ color: interest.shared ? colors.onPrimary : colors.white }}>
                  {interest.label}
                </Text>
              </View>
            ))}
          </View>
        ) : null}
      </Pressable>
    </Animated.View>
  );
});

const styles = StyleSheet.create({
  card: {
    position: "absolute",
    borderRadius: radii.xl,
    overflow: "hidden",
    backgroundColor: colors.surface,
    ...shadows.card
  },
  photo: { ...StyleSheet.absoluteFillObject, backgroundColor: colors.surfaceMuted },
  dots: { position: "absolute", top: spacing.sm, left: spacing.md, right: spacing.md, flexDirection: "row", gap: 4 },
  dot: { flex: 1, height: 3, borderRadius: 2, backgroundColor: "rgba(255,255,255,0.35)" },
  dotActive: { backgroundColor: colors.white },
  tapZone: { position: "absolute", top: 0, bottom: "35%", width: "50%" },
  stamp: {
    position: "absolute",
    top: spacing.xxl,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs,
    borderWidth: 3,
    borderRadius: radii.md
  },
  likeStamp: { left: spacing.lg, borderColor: colors.primary, transform: [{ rotate: "-12deg" }] },
  passStamp: { right: spacing.lg, borderColor: colors.pass, transform: [{ rotate: "12deg" }] },
  info: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    padding: spacing.lg,
    paddingTop: spacing.xxxl,
    gap: spacing.xs,
    backgroundColor: "rgba(12, 8, 10, 0.62)"
  },
  nameRow: { flexDirection: "row", alignItems: "center", justifyContent: "space-between" },
  shadowText: { color: colors.white },
  meta: { flexDirection: "row", gap: spacing.md, flexWrap: "wrap" },
  metaText: { color: "rgba(255,255,255,0.86)" },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 6, marginTop: spacing.xxs },
  chip: { borderRadius: radii.pill, paddingHorizontal: spacing.sm, paddingVertical: 3, backgroundColor: "rgba(255,255,255,0.16)" },
  chipShared: { backgroundColor: colors.accent }
});
