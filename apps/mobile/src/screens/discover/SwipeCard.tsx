import React, { forwardRef, memo, useImperativeHandle, useMemo, useRef } from "react";
import { Animated, PanResponder, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { PublicProfile, SwipeAction } from "../../api/types";
import { PhotoCarousel } from "../../components/PhotoCarousel";
import { useTheme } from "../../theme";
import { Text } from "../../ui";
import { distanceLabel } from "../../utils/format";

const SWIPE_THRESHOLD = 110;

export type SwipeCardHandle = { swipe: (action: SwipeAction) => void };

type Props = {
  profile: PublicProfile;
  width: number;
  height: number;
  isTop: boolean;
  onSwiped: (profile: PublicProfile, action: SwipeAction) => void;
  onOpen: (profile: PublicProfile) => void;
};

export const SwipeCard = memo(
  forwardRef<SwipeCardHandle, Props>(function SwipeCard({ profile, width, height, isTop, onSwiped, onOpen }, ref) {
    const theme = useTheme();
    const position = useRef(new Animated.ValueXY()).current;
    const leaving = useRef(false);

    const flyOut = (action: SwipeAction) => {
      if (leaving.current) return;
      leaving.current = true;
      Animated.timing(position, {
        toValue: { x: (action === "like" ? 1 : -1) * (width * 1.5), y: 40 },
        duration: 220,
        useNativeDriver: false
      }).start(() => onSwiped(profile, action));
    };

    const flyOutRef = useRef(flyOut);
    flyOutRef.current = flyOut;

    useImperativeHandle(ref, () => ({ swipe: (action: SwipeAction) => flyOutRef.current(action) }));

    const responder = useMemo(
      () =>
        PanResponder.create({
          onMoveShouldSetPanResponder: (_, gesture) => isTop && Math.abs(gesture.dx) > 8 && Math.abs(gesture.dx) > Math.abs(gesture.dy),
          onPanResponderMove: Animated.event([null, { dx: position.x, dy: position.y }], { useNativeDriver: false }),
          onPanResponderRelease: (_, gesture) => {
            if (gesture.dx > SWIPE_THRESHOLD) {
              flyOutRef.current("like");
            } else if (gesture.dx < -SWIPE_THRESHOLD) {
              flyOutRef.current("pass");
            } else {
              Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
            }
          },
          onPanResponderTerminate: () => {
            Animated.spring(position, { toValue: { x: 0, y: 0 }, friction: 6, useNativeDriver: false }).start();
          }
        }),
      [isTop, position]
    );

    const rotate = position.x.interpolate({
      inputRange: [-width, 0, width],
      outputRange: ["-10deg", "0deg", "10deg"]
    });
    const likeOpacity = position.x.interpolate({ inputRange: [0, SWIPE_THRESHOLD], outputRange: [0, 1], extrapolate: "clamp" });
    const passOpacity = position.x.interpolate({ inputRange: [-SWIPE_THRESHOLD, 0], outputRange: [1, 0], extrapolate: "clamp" });
    const distance = distanceLabel(profile.distanceKm);

    return (
      <Animated.View
        {...(isTop ? responder.panHandlers : {})}
        accessibilityLabel={`${profile.firstName}, ${profile.age} ans`}
        style={[
          styles.card,
          theme.shadow,
          {
            width,
            height,
            borderRadius: theme.radii.xl,
            backgroundColor: theme.colors.surface,
            transform: isTop ? [...position.getTranslateTransform(), { rotate }] : [{ scale: 0.96 }, { translateY: 10 }]
          }
        ]}
        testID={isTop ? "discover-card" : undefined}
      >
        <PhotoCarousel name={profile.firstName} photos={profile.photos} style={StyleSheet.absoluteFill} />
        <Animated.View style={[styles.stamp, styles.stampLike, { borderColor: theme.colors.like, opacity: likeOpacity }]} pointerEvents="none">
          <Text style={{ color: theme.colors.like }} variant="heading">
            J&apos;AIME
          </Text>
        </Animated.View>
        <Animated.View style={[styles.stamp, styles.stampPass, { borderColor: "#FFFFFF", opacity: passOpacity }]} pointerEvents="none">
          <Text style={styles.white} variant="heading">
            PASSER
          </Text>
        </Animated.View>
        <Pressable
          accessibilityHint="Ouvre le profil complet"
          accessibilityLabel={`Voir le profil de ${profile.firstName}`}
          accessibilityRole="button"
          onPress={() => onOpen(profile)}
          style={[styles.info, { backgroundColor: "rgba(23, 16, 26, 0.62)" }]}
          testID={isTop ? "discover-open-profile" : undefined}
        >
          <View style={styles.infoText}>
            {profile.likedYou ? (
              <View style={[styles.liked, { backgroundColor: theme.colors.accent }]}>
                <Ionicons color="#FFFFFF" name="heart" size={12} />
                <Text style={styles.white} variant="caption">
                  Vous a liké
                </Text>
              </View>
            ) : null}
            <Text style={styles.white} variant="title">
              {profile.firstName}, {profile.age}
            </Text>
            {distance || profile.city ? (
              <Text style={styles.whiteMuted} variant="caption">
                {[profile.city, distance].filter(Boolean).join(" · ")}
              </Text>
            ) : null}
            {profile.interests.length > 0 ? (
              <Text numberOfLines={1} style={styles.whiteMuted} variant="caption">
                {profile.interests.slice(0, 4).map((interest) => interest.label).join(" · ")}
              </Text>
            ) : null}
          </View>
          <Ionicons color="#FFFFFF" name="information-circle-outline" size={28} />
        </Pressable>
      </Animated.View>
    );
  })
);

const styles = StyleSheet.create({
  card: { position: "absolute", overflow: "hidden" },
  stamp: { position: "absolute", top: 36, borderWidth: 3, borderRadius: 10, paddingHorizontal: 12, paddingVertical: 4, zIndex: 3 },
  stampLike: { left: 24, transform: [{ rotate: "-12deg" }] },
  stampPass: { right: 24, transform: [{ rotate: "12deg" }] },
  info: { position: "absolute", left: 0, right: 0, bottom: 0, padding: 18, flexDirection: "row", alignItems: "flex-end", gap: 12, zIndex: 2 },
  infoText: { flex: 1, gap: 4 },
  liked: { flexDirection: "row", alignSelf: "flex-start", alignItems: "center", gap: 4, paddingHorizontal: 8, paddingVertical: 2, borderRadius: 999 },
  white: { color: "#FFFFFF" },
  whiteMuted: { color: "rgba(255,255,255,0.85)" }
});
