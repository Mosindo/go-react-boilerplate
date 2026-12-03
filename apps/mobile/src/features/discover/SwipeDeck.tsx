import React, { forwardRef, useImperativeHandle, useMemo, useRef } from "react";
import { Animated, PanResponder, StyleSheet, useWindowDimensions, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { PublicProfile, SwipeDirection } from "../../api/types";
import { distanceLabel } from "../../lib/format";
import { useTheme } from "../../theme/ThemeProvider";
import { AppText, IconButton } from "../../ui";
import { PhotoCarousel } from "./PhotoCarousel";
import { DemoBadge } from "./ProfileView";

const THRESHOLD = 110;

export type SwipeDeckHandle = { swipe: (direction: SwipeDirection) => void };

type Props = {
  profiles: PublicProfile[];
  onSwipe: (profile: PublicProfile, direction: SwipeDirection) => void;
  onOpen: (profile: PublicProfile) => void;
};

/**
 * Card stack with a drag gesture (right = like, left = pass). The same
 * actions are available through buttons for accessibility.
 */
export const SwipeDeck = forwardRef<SwipeDeckHandle, Props>(function SwipeDeck({ profiles, onSwipe, onOpen }, ref) {
  const t = useTheme();
  const { width } = useWindowDimensions();
  const position = useRef(new Animated.ValueXY()).current;
  const animating = useRef(false);
  const top = profiles[0];
  const next = profiles[1];

  const latest = useRef({ top, onSwipe });
  latest.current = { top, onSwipe };

  const fling = (direction: SwipeDirection, velocity = 0) => {
    const current = latest.current.top;
    if (!current || animating.current) {
      return;
    }
    animating.current = true;
    Animated.timing(position, {
      toValue: { x: (direction === "like" ? 1 : -1) * width * 1.4, y: 0 },
      duration: Math.max(160, 280 - Math.abs(velocity) * 60),
      useNativeDriver: false
    }).start(() => {
      position.setValue({ x: 0, y: 0 });
      animating.current = false;
      latest.current.onSwipe(current, direction);
    });
  };

  useImperativeHandle(ref, () => ({ swipe: (direction) => fling(direction) }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > THRESHOLD || g.vx > 0.9) {
            fling("like", g.vx);
          } else if (g.dx < -THRESHOLD || g.vx < -0.9) {
            fling("pass", g.vx);
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        },
        onPanResponderTerminate: () => {
          Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start();
        }
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [position, width]
  );

  const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-14deg", "0deg", "14deg"] });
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
  const nextScale = position.x.interpolate({
    inputRange: [-width, 0, width],
    outputRange: [1, 0.95, 1],
    extrapolate: "clamp"
  });

  return (
    <View style={styles.deck}>
      {next ? (
        <Animated.View key={next.id} style={[styles.card, { transform: [{ scale: nextScale }] }]}>
          <Card onOpen={() => undefined} profile={next} />
        </Animated.View>
      ) : null}
      {top ? (
        <Animated.View
          key={top.id}
          style={[styles.card, { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }]}
          testID="swipe-card"
          {...responder.panHandlers}
        >
          <Card onOpen={() => onOpen(top)} profile={top} />
          <Animated.View
            pointerEvents="none"
            style={[styles.stamp, styles.stampLike, { opacity: likeOpacity, borderColor: t.colors.like }]}
          >
            <AppText style={[styles.stampText, { color: t.colors.like }]}>J’AIME</AppText>
          </Animated.View>
          <Animated.View
            pointerEvents="none"
            style={[styles.stamp, styles.stampPass, { opacity: passOpacity, borderColor: t.colors.pass }]}
          >
            <AppText style={[styles.stampText, { color: t.colors.pass }]}>PASSER</AppText>
          </Animated.View>
        </Animated.View>
      ) : null}
    </View>
  );
});

function Card({ profile, onOpen }: { profile: PublicProfile; onOpen: () => void }) {
  const t = useTheme();
  const distance = distanceLabel(profile.distanceKm);
  return (
    <View style={[styles.cardInner, { backgroundColor: t.colors.surface, borderRadius: t.radii.xl }]}>
      <PhotoCarousel name={profile.firstName} photos={profile.photos} priority="high" style={StyleSheet.absoluteFill} />
      <View pointerEvents="box-none" style={styles.shade}>
        <View pointerEvents="none" style={styles.shadeLayer1} />
        <View pointerEvents="none" style={styles.shadeLayer2} />
        <View style={styles.info}>
          <View style={styles.infoText}>
            <View style={styles.nameRow}>
              <AppText numberOfLines={1} style={styles.name} testID="card-name">
                {profile.firstName}, {profile.age}
              </AppText>
              {profile.isDemo ? <DemoBadge /> : null}
            </View>
            {distance || profile.city ? (
              <View style={styles.metaRow}>
                <Ionicons color="#FFFFFF" name="location-outline" size={14} />
                <AppText style={styles.meta}>{[profile.city, distance].filter(Boolean).join(" · ")}</AppText>
              </View>
            ) : null}
            {profile.interests.length > 0 ? (
              <AppText numberOfLines={1} style={styles.meta}>
                {profile.interests
                  .slice(0, 3)
                  .map((i) => i.label)
                  .join(" · ")}
              </AppText>
            ) : null}
          </View>
          <IconButton
            background="rgba(255,255,255,0.18)"
            color="#FFFFFF"
            icon="chevron-up"
            label={`Voir le profil complet de ${profile.firstName}`}
            onPress={onOpen}
            testID="card-open"
          />
        </View>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  deck: { flex: 1, width: "100%", maxWidth: 520, alignSelf: "center" },
  card: { ...StyleSheet.absoluteFillObject },
  cardInner: {
    flex: 1,
    overflow: "hidden",
    shadowColor: "#000",
    shadowOpacity: 0.3,
    shadowRadius: 20,
    shadowOffset: { width: 0, height: 10 },
    elevation: 6
  },
  shade: { ...StyleSheet.absoluteFillObject, justifyContent: "flex-end" },
  shadeLayer1: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    height: "45%",
    backgroundColor: "rgba(10,6,10,0.25)"
  },
  shadeLayer2: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    height: "26%",
    backgroundColor: "rgba(10,6,10,0.45)"
  },
  info: { flexDirection: "row", alignItems: "flex-end", padding: 18, gap: 10 },
  infoText: { flex: 1, gap: 4 },
  nameRow: { flexDirection: "row", alignItems: "center", gap: 8 },
  name: { color: "#FFFFFF", fontSize: 30, fontWeight: "800", letterSpacing: -0.5, flexShrink: 1 },
  metaRow: { flexDirection: "row", alignItems: "center", gap: 4 },
  meta: { color: "#FFFFFF", fontSize: 15, opacity: 0.92 },
  stamp: { position: "absolute", top: 36, borderWidth: 3, borderRadius: 12, paddingHorizontal: 12, paddingVertical: 4 },
  stampLike: { left: 24, transform: [{ rotate: "-12deg" }] },
  stampPass: { right: 24, transform: [{ rotate: "12deg" }] },
  stampText: { fontSize: 26, fontWeight: "900", letterSpacing: 2 }
});
