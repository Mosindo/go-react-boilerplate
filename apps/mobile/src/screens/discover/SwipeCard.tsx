import React, { forwardRef, useImperativeHandle, useMemo, useRef } from "react";
import { Animated, PanResponder, Platform, StyleSheet, View, useWindowDimensions } from "react-native";
import { LinearGradient } from "expo-linear-gradient";
import { Ionicons } from "@expo/vector-icons";
import type { PublicProfile } from "../../api/types";
import { PhotoCarousel } from "../../components/PhotoCarousel";
import { formatDistance } from "../../lib/format";
import { radii, spacing, useTheme } from "../../theme";
import { IconButton, Text } from "../../ui";

export type SwipeDirection = "like" | "pass";
export type SwipeCardHandle = { swipe: (direction: SwipeDirection) => void };

type Props = {
  profile: PublicProfile;
  onSwiped: (direction: SwipeDirection) => void;
  onOpenProfile: () => void;
};

const useNative = Platform.OS !== "web";

export const SwipeCard = forwardRef<SwipeCardHandle, Props>(function SwipeCard({ profile, onSwiped, onOpenProfile }, ref) {
  const { colors } = useTheme();
  const { width } = useWindowDimensions();
  const position = useRef(new Animated.ValueXY()).current;
  const done = useRef(false);
  const threshold = Math.min(140, width * 0.28);

  const fling = (direction: SwipeDirection) => {
    if (done.current) {
      return;
    }
    done.current = true;
    Animated.timing(position, {
      toValue: { x: (direction === "like" ? 1 : -1) * width * 1.3, y: 40 },
      duration: 240,
      useNativeDriver: useNative
    }).start(() => onSwiped(direction));
  };

  useImperativeHandle(ref, () => ({ swipe: fling }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > threshold || g.vx > 1.2) {
            fling("like");
          } else if (g.dx < -threshold || g.vx < -1.2) {
            fling("pass");
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        },
        onPanResponderTerminate: () => {
          Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
        }
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [threshold]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [0, threshold], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-threshold, 0], outputRange: [1, 0], extrapolate: "clamp" });
  const distance = formatDistance(profile.distanceKm);

  return (
    <Animated.View
      {...responder.panHandlers}
      accessibilityHint="Glissez à droite pour aimer, à gauche pour passer"
      style={[
        styles.card,
        { backgroundColor: colors.surfaceAlt, transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }
      ]}
      testID={`card-${profile.userId}`}
    >
      <PhotoCarousel name={profile.firstName} photos={profile.photos} style={StyleSheet.absoluteFill}>
        <LinearGradient colors={["transparent", "rgba(20,12,16,0.88)"]} pointerEvents="none" style={styles.gradient} />
      </PhotoCarousel>

      <Animated.View
        pointerEvents="none"
        style={[styles.stamp, styles.stampLike, { opacity: likeOpacity, borderColor: colors.like }]}
      >
        <Text style={[styles.stampText, { color: colors.like }]}>JâAIME</Text>
      </Animated.View>
      <Animated.View
        pointerEvents="none"
        style={[styles.stamp, styles.stampPass, { opacity: passOpacity, borderColor: "#FFFFFF" }]}
      >
        <Text style={[styles.stampText, { color: "#FFFFFF" }]}>PASSER</Text>
      </Animated.View>

      <View style={styles.info}>
        <View style={styles.flex}>
          <Text numberOfLines={1} style={styles.name} tone="inverse" variant="title">
            {profile.firstName}, {profile.age}
          </Text>
          {profile.jobTitle ? (
            <Text numberOfLines={1} style={styles.meta} tone="inverse">
              {profile.jobTitle}
            </Text>
          ) : null}
          <View style={styles.metaRow}>
            {distance ? (
              <View style={styles.metaItem}>
                <Ionicons color="rgba(255,255,255,0.85)" name="location-outline" size={15} />
                <Text style={styles.meta} tone="inverse" variant="caption">
                  {distance}
                </Text>
              </View>
            ) : null}
            {profile.interests.slice(0, 3).map((i) => (
              <View key={i.slug} style={styles.pill}>
                <Text tone="inverse" variant="caption">
                  {i.label}
                </Text>
              </View>
            ))}
            {profile.isDemo ? (
              <View style={styles.pill}>
                <Text tone="inverse" variant="caption">
                  Démo
                </Text>
              </View>
            ) : null}
          </View>
        </View>
        <IconButton
          background="rgba(255,255,255,0.2)"
          color="#FFFFFF"
          icon="information"
          label={`Voir le profil de ${profile.firstName}`}
          onPress={onOpenProfile}
          testID="card-open-profile"
        />
      </View>
    </Animated.View>
  );
});

const styles = StyleSheet.create({
  card: {
    ...StyleSheet.absoluteFillObject,
    borderRadius: radii.xl,
    overflow: "hidden",
    shadowColor: "#000",
    shadowOpacity: 0.18,
    shadowRadius: 18,
    shadowOffset: { width: 0, height: 10 },
    elevation: 6
  },
  gradient: { position: "absolute", left: 0, right: 0, bottom: 0, height: "50%" },
  info: {
    position: "absolute",
    left: spacing.lg,
    right: spacing.md,
    bottom: spacing.lg,
    flexDirection: "row",
    alignItems: "flex-end",
    gap: spacing.sm
  },
  flex: { flex: 1, gap: 4 },
  name: { fontSize: 30, lineHeight: 36 },
  meta: { opacity: 0.9 },
  metaRow: { flexDirection: "row", flexWrap: "wrap", gap: 6, alignItems: "center", marginTop: 4 },
  metaItem: { flexDirection: "row", alignItems: "center", gap: 3 },
  pill: { backgroundColor: "rgba(255,255,255,0.18)", paddingHorizontal: 9, paddingVertical: 3, borderRadius: radii.pill },
  stamp: { position: "absolute", top: 48, borderWidth: 3, borderRadius: radii.sm, paddingHorizontal: 12, paddingVertical: 4 },
  stampLike: { left: 24, transform: [{ rotate: "-14deg" }] },
  stampPass: { right: 24, transform: [{ rotate: "14deg" }] },
  stampText: { fontSize: 28, fontWeight: "800", letterSpacing: 2 }
});
