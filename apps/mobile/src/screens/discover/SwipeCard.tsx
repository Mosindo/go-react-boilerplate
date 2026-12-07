import { Ionicons } from "@expo/vector-icons";
import { Image } from "expo-image";
import { LinearGradient } from "expo-linear-gradient";
import React, { forwardRef, useImperativeHandle, useMemo, useRef, useState } from "react";
import { Animated, PanResponder, Pressable, StyleSheet, View, useWindowDimensions } from "react-native";
import type { ProfileCard, SwipeAction } from "../../api/types";
import { formatDistance } from "../../lib/format";
import { useTheme } from "../../theme/ThemeProvider";
import { Text } from "../../ui";

export type SwipeCardHandle = { swipe: (action: SwipeAction) => void };

const THRESHOLD = 110;

/**
 * Top card of the deck. Drag right to like, left to pass; tap the sides to
 * browse photos. Buttons below the deck offer the same actions without
 * gestures (accessibility, web).
 */
export const SwipeCard = forwardRef<SwipeCardHandle, { card: ProfileCard; onSwiped: (action: SwipeAction) => void; onOpen: () => void }>(
  function SwipeCard({ card, onSwiped, onOpen }, ref) {
    const { colors, radii } = useTheme();
    const { width } = useWindowDimensions();
    const position = useRef(new Animated.ValueXY()).current;
    const [photoIndex, setPhotoIndex] = useState(0);
    const done = useRef(false);

    const flyOut = (action: SwipeAction) => {
      if (done.current) return;
      done.current = true;
      Animated.timing(position, {
        toValue: { x: (action === "like" ? 1 : -1) * (width + 120), y: 30 },
        duration: 230,
        useNativeDriver: false
      }).start(() => onSwiped(action));
    };

    useImperativeHandle(ref, () => ({ swipe: flyOut }));

    const responder = useMemo(
      () =>
        PanResponder.create({
          onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > 8 && Math.abs(g.dx) > Math.abs(g.dy),
          onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
          onPanResponderRelease: (_, g) => {
            if (g.dx > THRESHOLD) flyOut("like");
            else if (g.dx < -THRESHOLD) flyOut("pass");
            else Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        }),
      // eslint-disable-next-line react-hooks/exhaustive-deps
      [card.userId]
    );

    const rotate = position.x.interpolate({ inputRange: [-width, 0, width], outputRange: ["-12deg", "0deg", "12deg"] });
    const likeOpacity = position.x.interpolate({ inputRange: [20, THRESHOLD], outputRange: [0, 1], extrapolate: "clamp" });
    const passOpacity = position.x.interpolate({ inputRange: [-THRESHOLD, -20], outputRange: [1, 0], extrapolate: "clamp" });
    const photo = card.photos[photoIndex];
    const distance = formatDistance(card.distanceKm);

    return (
      <Animated.View
        {...responder.panHandlers}
        testID="swipe-card"
        accessible
        accessibilityLabel={`${card.firstName}, ${card.age} ans`}
        style={[
          styles.card,
          { borderRadius: radii.lg, backgroundColor: colors.surfaceAlt, transform: [...position.getTranslateTransform(), { rotate }] }
        ]}
      >
        {photo ? <Image source={{ uri: photo.url }} style={StyleSheet.absoluteFill} contentFit="cover" transition={120} /> : null}
        {card.photos.length > 1 ? (
          <View style={styles.bars}>
            {card.photos.map((p, i) => (
              <View key={p.id} style={[styles.bar, { backgroundColor: i === photoIndex ? "#fff" : "rgba(255,255,255,0.4)" }]} />
            ))}
          </View>
        ) : null}
        <Pressable
          accessibilityLabel="Photo précédente"
          style={[styles.zone, { left: 0 }]}
          onPress={() => setPhotoIndex((i) => Math.max(0, i - 1))}
        />
        <Pressable
          accessibilityLabel="Photo suivante"
          style={[styles.zone, { right: 0 }]}
          onPress={() => setPhotoIndex((i) => Math.min(card.photos.length - 1, i + 1))}
        />

        <Animated.View style={[styles.stamp, styles.stampLike, { opacity: likeOpacity, borderColor: colors.like }]}>
          <Text variant="heading" weight="700" style={{ color: colors.like }}>
            J’AIME
          </Text>
        </Animated.View>
        <Animated.View style={[styles.stamp, styles.stampPass, { opacity: passOpacity, borderColor: "#fff" }]}>
          <Text variant="heading" weight="700" tone="inverse">
            PASSER
          </Text>
        </Animated.View>

        <LinearGradient colors={["transparent", "rgba(10,7,6,0.88)"]} style={styles.info} pointerEvents="box-none">
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={`Voir le profil de ${card.firstName}`}
            onPress={onOpen}
            style={styles.infoPress}
          >
            <View style={styles.flex}>
              <Text variant="title" tone="inverse">
                {card.firstName}, {card.age}
              </Text>
              {card.jobTitle ? (
                <Text tone="inverse" numberOfLines={1} style={styles.dim}>
                  {card.jobTitle}
                </Text>
              ) : null}
              {distance || card.city ? (
                <Text variant="label" tone="inverse" style={styles.dim}>
                  {[distance, card.city].filter(Boolean).join(" · ")}
                </Text>
              ) : null}
            </View>
            <Ionicons name="information-circle-outline" size={28} color="#fff" />
          </Pressable>
        </LinearGradient>
      </Animated.View>
    );
  }
);

const styles = StyleSheet.create({
  card: { ...StyleSheet.absoluteFillObject, overflow: "hidden" },
  bars: { position: "absolute", top: 10, left: 12, right: 12, flexDirection: "row", gap: 4, zIndex: 3 },
  bar: { flex: 1, height: 3, borderRadius: 2 },
  zone: { position: "absolute", top: 0, bottom: 120, width: "45%", zIndex: 2 },
  stamp: { position: "absolute", top: 40, paddingHorizontal: 14, paddingVertical: 6, borderWidth: 3, borderRadius: 10, zIndex: 4 },
  stampLike: { left: 24, transform: [{ rotate: "-14deg" }] },
  stampPass: { right: 24, transform: [{ rotate: "14deg" }] },
  info: { position: "absolute", left: 0, right: 0, bottom: 0, paddingTop: 80, zIndex: 3 },
  infoPress: { flexDirection: "row", alignItems: "flex-end", padding: 18, gap: 12 },
  flex: { flex: 1 },
  dim: { opacity: 0.88 }
});
