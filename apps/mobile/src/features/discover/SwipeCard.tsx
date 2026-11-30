import React, { forwardRef, useImperativeHandle, useMemo, useRef, useState } from "react";
import { Animated, PanResponder, Pressable, StyleSheet, View, useWindowDimensions } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { DiscoverProfile, SwipeAction } from "../../api/types";
import { distanceLabel } from "../../lib/format";
import { useTheme } from "../../theme";
import { Photo, Text } from "../../ui";

export type SwipeCardHandle = { swipe: (action: SwipeAction) => void };

type SwipeCardProps = {
  profile: DiscoverProfile;
  active: boolean;
  onSwiped: (action: SwipeAction) => void;
  onOpen: () => void;
};

const SWIPE_THRESHOLD = 110;

/**
 * Draggable profile card. Dragging past the threshold (or using the buttons
 * below the deck) likes or passes. Tapping the left/right edges browses
 * photos; tapping the bottom opens the full profile.
 */
export const SwipeCard = forwardRef<SwipeCardHandle, SwipeCardProps>(function SwipeCard({ profile, active, onSwiped, onOpen }, ref) {
  const { colors, radii } = useTheme();
  const { width } = useWindowDimensions();
  const position = useRef(new Animated.ValueXY()).current;
  const [photoIndex, setPhotoIndex] = useState(0);
  const exitX = Math.max(width, 500) * 1.3;

  // The pan gesture drives this value from JS, so every animation on it must
  // stay on the JS driver (mixing drivers on one value is not allowed).
  const fly = (action: SwipeAction) => {
    Animated.timing(position, {
      toValue: { x: action === "like" ? exitX : -exitX, y: 40 },
      duration: 220,
      useNativeDriver: false
    }).start(() => onSwiped(action));
  };

  useImperativeHandle(ref, () => ({ swipe: fly }));

  const responder = useMemo(
    () =>
      PanResponder.create({
        onMoveShouldSetPanResponder: (_, g) => active && Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
        onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
        onPanResponderRelease: (_, g) => {
          if (g.dx > SWIPE_THRESHOLD || g.vx > 1.2) {
            fly("like");
          } else if (g.dx < -SWIPE_THRESHOLD || g.vx < -1.2) {
            fly("pass");
          } else {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        },
        onPanResponderTerminate: () => {
          Animated.spring(position, { toValue: { x: 0, y: 0 }, useNativeDriver: false }).start();
        }
      }),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [active]
  );

  const rotate = position.x.interpolate({ inputRange: [-300, 0, 300], outputRange: ["-10deg", "0deg", "10deg"] });
  const likeOpacity = position.x.interpolate({ inputRange: [20, SWIPE_THRESHOLD], outputRange: [0, 1], extrapolate: "clamp" });
  const passOpacity = position.x.interpolate({ inputRange: [-SWIPE_THRESHOLD, -20], outputRange: [1, 0], extrapolate: "clamp" });
  const photo = profile.photos[photoIndex];
  const distance = distanceLabel(profile.distanceKm);

  return (
    <Animated.View
      {...responder.panHandlers}
      accessibilityHint="Utilisez les boutons J'aime ou Passer sous la carte"
      accessibilityLabel={`${profile.firstName}, ${profile.age} ans`}
      style={[
        styles.card,
        { borderRadius: radii.xl, backgroundColor: colors.surfaceMuted },
        { transform: [{ translateX: position.x }, { translateY: position.y }, { rotate }] }
      ]}
      testID={active ? "discover-card" : undefined}
    >
      <Photo photo={photo} priority={active ? "high" : "normal"} style={StyleSheet.absoluteFill} />

      {profile.photos.length > 1 ? (
        <View style={styles.dots}>
          {profile.photos.map((p, i) => (
            <View key={p.id} style={[styles.dot, { backgroundColor: i === photoIndex ? "#fff" : "rgba(255,255,255,0.45)" }]} />
          ))}
        </View>
      ) : null}
      <Pressable
        accessibilityLabel="Photo précédente"
        onPress={() => setPhotoIndex((i) => Math.max(0, i - 1))}
        style={[styles.edge, { left: 0 }]}
      />
      <Pressable
        accessibilityLabel="Photo suivante"
        onPress={() => setPhotoIndex((i) => Math.min(profile.photos.length - 1, i + 1))}
        style={[styles.edge, { right: 0 }]}
      />

      <Animated.View style={[styles.stamp, styles.stampLike, { opacity: likeOpacity, borderColor: "#fff", backgroundColor: colors.like }]}>
        <Text style={styles.stampText} variant="heading">
          J’AIME
        </Text>
      </Animated.View>
      <Animated.View
        style={[styles.stamp, styles.stampPass, { opacity: passOpacity, borderColor: "#fff", backgroundColor: "rgba(40,30,35,0.8)" }]}
      >
        <Text style={styles.stampText} variant="heading">
          PASSER
        </Text>
      </Animated.View>

      <Pressable
        accessibilityHint="Ouvre le profil complet"
        accessibilityRole="button"
        onPress={onOpen}
        style={[styles.info, { backgroundColor: colors.scrim }]}
        testID={active ? "discover-open-profile" : undefined}
      >
        <View style={styles.nameRow}>
          <Text numberOfLines={1} style={styles.name} tone="inverse" variant="title">
            {profile.firstName}, {profile.age}
          </Text>
          <Ionicons color="#fff" name="information-circle-outline" size={26} />
        </View>
        <View style={styles.tags}>
          {profile.likedYou ? <Tag icon="heart" text="Vous a liké" /> : null}
          {distance ? <Tag icon="location" text={distance} /> : null}
          {profile.sharedInterests > 0 ? (
            <Tag icon="sparkles" text={`${profile.sharedInterests} intérêt${profile.sharedInterests > 1 ? "s" : ""} en commun`} />
          ) : null}
          {profile.isDemo ? <Tag icon="flask" text="Démo" /> : null}
        </View>
        {profile.bio ? (
          <Text numberOfLines={2} style={styles.bio} tone="inverse">
            {profile.bio}
          </Text>
        ) : null}
      </Pressable>
    </Animated.View>
  );
});

function Tag({ icon, text }: { icon: keyof typeof Ionicons.glyphMap; text: string }) {
  return (
    <View style={styles.tag}>
      <Ionicons color="#fff" name={icon} size={13} />
      <Text style={{ color: "#fff" }} variant="caption">
        {text}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    ...StyleSheet.absoluteFillObject,
    overflow: "hidden"
  },
  dots: {
    position: "absolute",
    top: 10,
    left: 12,
    right: 12,
    flexDirection: "row",
    gap: 4
  },
  dot: {
    flex: 1,
    height: 3,
    borderRadius: 2
  },
  edge: {
    position: "absolute",
    top: 0,
    bottom: 140,
    width: "35%"
  },
  stamp: {
    position: "absolute",
    top: 40,
    paddingHorizontal: 14,
    paddingVertical: 6,
    borderRadius: 10,
    borderWidth: 2
  },
  stampLike: {
    left: 24,
    transform: [{ rotate: "-12deg" }]
  },
  stampPass: {
    right: 24,
    transform: [{ rotate: "12deg" }]
  },
  stampText: {
    color: "#fff",
    letterSpacing: 2
  },
  info: {
    position: "absolute",
    left: 0,
    right: 0,
    bottom: 0,
    padding: 18,
    gap: 8
  },
  nameRow: {
    flexDirection: "row",
    alignItems: "center",
    gap: 8
  },
  name: {
    flex: 1
  },
  tags: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: 6
  },
  tag: {
    flexDirection: "row",
    alignItems: "center",
    gap: 4,
    paddingHorizontal: 10,
    paddingVertical: 4,
    borderRadius: 999,
    backgroundColor: "rgba(255,255,255,0.18)"
  },
  bio: {
    opacity: 0.92
  }
});
