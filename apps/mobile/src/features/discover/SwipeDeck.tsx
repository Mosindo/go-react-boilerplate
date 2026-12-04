import React, { forwardRef, useImperativeHandle, useMemo, useRef, useState } from "react";
import { Animated, PanResponder, Pressable, StyleSheet, useWindowDimensions, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { PublicProfile } from "../../api/types";
import { useTheme } from "../../theme";
import { DemoBadge, RemoteImage, Text } from "../../ui";
import { distanceLabel } from "../../utils/format";

export type SwipeDirection = "like" | "pass";

export type SwipeDeckHandle = { swipe: (direction: SwipeDirection) => void };

type SwipeDeckProps = {
  profiles: PublicProfile[];
  onSwipe: (profile: PublicProfile, direction: SwipeDirection) => void;
  onOpen: (profile: PublicProfile) => void;
};

/**
 * Card stack: drag right to like, left to pass, or use the buttons (accessible
 * alternative). Only the two top cards are rendered.
 */
export const SwipeDeck = forwardRef<SwipeDeckHandle, SwipeDeckProps>(function SwipeDeck(
  { profiles, onSwipe, onOpen },
  ref
) {
  const { width } = useWindowDimensions();
  const threshold = Math.min(width, 520) * 0.28;
  const position = useRef(new Animated.ValueXY()).current;
  const animating = useRef(false);
  const top = profiles[0];
  const topRef = useRef(top);
  topRef.current = top;

  const finish = (direction: SwipeDirection) => {
    const current = topRef.current;
    if (!current || animating.current) return;
    animating.current = true;
    Animated.timing(position, {
      toValue: { x: (direction === "like" ? 1 : -1) * width * 1.3, y: 40 },
      duration: 240,
      useNativeDriver: false
    }).start(() => {
      position.setValue({ x: 0, y: 0 });
      animating.current = false;
      onSwipe(current, direction);
    });
  };
  const finishRef = useRef(finish);
  finishRef.current = finish;

  useImperativeHandle(ref, () => ({ swipe: (direction) => finishRef.current(direction) }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > threshold || g.vx > 1.2) {
            finishRef.current("like");
          } else if (g.dx < -threshold || g.vx < -1.2) {
            finishRef.current("pass");
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        },
        onPanResponderTerminate: () => {
          Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start();
        }
      }),
    [position, threshold]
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

  return (
    <View style={styles.deck}>
      {profiles[1] ? (
        <Animated.View
          key={profiles[1].id}
          style={[styles.card, { transform: [{ scale: nextScale }] }]}
          pointerEvents="none"
        >
          <ProfileCard profile={profiles[1]} onOpen={() => undefined} />
        </Animated.View>
      ) : null}
      {top ? (
        <Animated.View
          key={top.id}
          {...responder.panHandlers}
          style={[styles.card, { transform: [...position.getTranslateTransform(), { rotate }] }]}
          testID="swipe-card"
        >
          <ProfileCard profile={top} onOpen={() => onOpen(top)} />
          <Animated.View style={[styles.stamp, styles.likeStamp, { opacity: likeOpacity }]} pointerEvents="none">
            <Text variant="title" style={styles.likeText}>
              J’AIME
            </Text>
          </Animated.View>
          <Animated.View style={[styles.stamp, styles.passStamp, { opacity: passOpacity }]} pointerEvents="none">
            <Text variant="title" style={styles.passText}>
              PASSER
            </Text>
          </Animated.View>
        </Animated.View>
      ) : null}
    </View>
  );
});

function ProfileCard({ profile, onOpen }: { profile: PublicProfile; onOpen: () => void }) {
  const { colors, radii } = useTheme();
  const [index, setIndex] = useState(0);
  const photos = profile.photos;
  const photo = photos[Math.min(index, photos.length - 1)];
  const distance = distanceLabel(profile.distanceKm);

  return (
    <View
      style={[
        styles.cardInner,
        { borderRadius: radii.xl, backgroundColor: colors.surfaceMuted, shadowColor: colors.shadow }
      ]}
    >
      <RemoteImage
        uri={photo?.url}
        style={StyleSheet.absoluteFill}
        accessibilityLabel={`Photo ${index + 1} sur ${photos.length} de ${profile.firstName}`}
        priority="high"
      />
      {photos.length > 1 ? (
        <>
          <View style={styles.progress} pointerEvents="none">
            {photos.map((p, i) => (
              <View key={p.id} style={[styles.progressBar, { opacity: i === index ? 1 : 0.4 }]} />
            ))}
          </View>
          <View style={styles.tapZones}>
            <Pressable
              style={styles.flex}
              accessibilityLabel="Photo précédente"
              onPress={() => setIndex((i) => Math.max(0, i - 1))}
            />
            <Pressable
              style={styles.flex}
              accessibilityLabel="Photo suivante"
              onPress={() => setIndex((i) => Math.min(photos.length - 1, i + 1))}
            />
          </View>
        </>
      ) : null}
      <Pressable
        style={styles.info}
        onPress={onOpen}
        accessibilityRole="button"
        accessibilityLabel={`Voir le profil de ${profile.firstName}`}
      >
        {profile.isDemo ? <DemoBadge /> : null}
        <View style={styles.nameRow}>
          <Text variant="display" style={styles.white} numberOfLines={1}>
            {profile.firstName}
            <Text variant="title" style={styles.whiteSoft}>
              {"  "}
              {profile.age}
            </Text>
          </Text>
          <Ionicons name="information-circle" size={28} color="#fff" />
        </View>
        {profile.jobTitle ? (
          <Text style={styles.whiteSoft} numberOfLines={1}>
            {profile.jobTitle}
          </Text>
        ) : null}
        {distance || profile.city ? (
          <View style={styles.metaRow}>
            <Ionicons name="location-outline" size={15} color="#fff" />
            <Text variant="label" style={styles.whiteSoft}>
              {[profile.city, distance].filter(Boolean).join(" · ")}
            </Text>
          </View>
        ) : null}
        {profile.interests.length ? (
          <View style={styles.tags}>
            {profile.interests.slice(0, 3).map((i) => (
              <View key={i.id} style={styles.tag}>
                <Text variant="caption" weight="600" style={styles.white}>
                  {i.label}
                </Text>
              </View>
            ))}
          </View>
        ) : null}
      </Pressable>
    </View>
  );
}

const styles = StyleSheet.create({
  deck: { flex: 1, width: "100%", maxWidth: 520, alignSelf: "center" },
  card: { ...StyleSheet.absoluteFillObject },
  cardInner: {
    flex: 1,
    overflow: "hidden",
    shadowOpacity: 0.18,
    shadowRadius: 18,
    shadowOffset: { width: 0, height: 10 },
    elevation: 6
  },
  flex: { flex: 1 },
  progress: { position: "absolute", top: 10, left: 12, right: 12, flexDirection: "row", gap: 4 },
  progressBar: { flex: 1, height: 3, borderRadius: 2, backgroundColor: "#fff" },
  tapZones: { ...StyleSheet.absoluteFillObject, bottom: "35%", flexDirection: "row" },
  info: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    padding: 20,
    paddingTop: 48,
    gap: 6,
    backgroundColor: "rgba(20, 12, 22, 0.55)"
  },
  nameRow: { flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 8 },
  metaRow: { flexDirection: "row", alignItems: "center", gap: 4 },
  white: { color: "#fff" },
  whiteSoft: { color: "rgba(255,255,255,0.88)" },
  tags: { flexDirection: "row", flexWrap: "wrap", gap: 6, marginTop: 4 },
  tag: { paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999, backgroundColor: "rgba(255,255,255,0.22)" },
  stamp: { position: "absolute", top: 40, paddingHorizontal: 14, paddingVertical: 6, borderWidth: 3, borderRadius: 12 },
  likeStamp: { left: 24, borderColor: "#4CC498", transform: [{ rotate: "-14deg" }] },
  passStamp: { right: 24, borderColor: "#F07167", transform: [{ rotate: "14deg" }] },
  likeText: { color: "#4CC498", letterSpacing: 2 },
  passText: { color: "#F07167", letterSpacing: 2 }
});
