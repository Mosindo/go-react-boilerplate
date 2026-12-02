import { Ionicons } from "@expo/vector-icons";
import { Image } from "expo-image";
import { LinearGradient } from "expo-linear-gradient";
import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { mediaUrl } from "../../api/client";
import type { PublicProfile } from "../../api/types";
import { formatDistance } from "../../lib/format";
import { radii, spacing, useTheme } from "../../theme";
import { Text } from "../../ui";

type ProfileCardProps = { profile: PublicProfile; onOpen: () => void };

/** Full-bleed card: tap the left/right edge to browse photos, the bottom to open the profile. */
export function ProfileCard({ profile, onOpen }: ProfileCardProps) {
  const { colors } = useTheme();
  const [index, setIndex] = useState(0);
  const photo = profile.photos[Math.min(index, profile.photos.length - 1)];
  const distance = formatDistance(profile.distanceKm);
  const count = profile.photos.length;

  return (
    <View style={[styles.card, { backgroundColor: colors.surfaceAlt }]}>
      {photo ? (
        <Image
          source={{ uri: mediaUrl(photo.url) ?? undefined }}
          style={StyleSheet.absoluteFill}
          contentFit="cover"
          transition={200}
          cachePolicy="memory-disk"
          accessibilityLabel={`Photo de ${profile.firstName}`}
        />
      ) : null}
      {count > 1 ? (
        <View style={styles.dots}>
          {profile.photos.map((p, i) => (
            <View key={p.id} style={[styles.dot, { backgroundColor: i === index ? "#FFFFFF" : "rgba(255,255,255,0.4)" }]} />
          ))}
        </View>
      ) : null}
      <View style={styles.tapZones}>
        <Pressable accessibilityLabel="Photo précédente" style={styles.flex} onPress={() => setIndex((i) => Math.max(0, i - 1))} />
        <Pressable accessibilityLabel="Photo suivante" style={styles.flex} onPress={() => setIndex((i) => Math.min(count - 1, i + 1))} />
      </View>
      <LinearGradient colors={["transparent", "rgba(15,10,12,0.85)"]} style={styles.gradient} pointerEvents="none" />
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`Voir le profil de ${profile.firstName}`}
        onPress={onOpen}
        style={styles.info}
        testID="card-open"
      >
        {profile.isDemo ? (
          <View style={styles.demo}>
            <Text variant="caption" weight="700" tone="inverse">
              Profil de démonstration
            </Text>
          </View>
        ) : null}
        <View style={styles.nameRow}>
          <Text variant="title" tone="inverse" numberOfLines={1} style={styles.flexShrink}>
            {profile.firstName}, {profile.age}
          </Text>
          <Ionicons name="information-circle-outline" size={26} color="#FFFFFF" />
        </View>
        <View style={styles.metaRow}>
          {profile.recentlyActive ? (
            <View style={styles.meta}>
              <View style={[styles.activeDot, { backgroundColor: "#7CC197" }]} />
              <Text variant="caption" tone="inverse">
                En ligne récemment
              </Text>
            </View>
          ) : null}
          {distance ? (
            <View style={styles.meta}>
              <Ionicons name="location-outline" size={14} color="#FFFFFF" />
              <Text variant="caption" tone="inverse">
                {distance}
              </Text>
            </View>
          ) : null}
          {profile.city ? (
            <Text variant="caption" tone="inverse" numberOfLines={1}>
              {profile.city}
            </Text>
          ) : null}
        </View>
        {profile.bio ? (
          <Text tone="inverse" numberOfLines={2} style={styles.bio}>
            {profile.bio}
          </Text>
        ) : null}
        {profile.interests.length > 0 ? (
          <View style={styles.chips}>
            {profile.interests.slice(0, 4).map((i) => (
              <View key={i.id} style={styles.chip}>
                <Text variant="caption" tone="inverse" weight="500">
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
  card: { flex: 1, borderRadius: radii.xl, overflow: "hidden" },
  dots: { position: "absolute", top: spacing.sm, left: spacing.sm, right: spacing.sm, flexDirection: "row", gap: 4, zIndex: 2 },
  dot: { flex: 1, height: 3, borderRadius: 2 },
  tapZones: { ...StyleSheet.absoluteFillObject, flexDirection: "row", bottom: "40%" },
  flex: { flex: 1 },
  flexShrink: { flexShrink: 1 },
  gradient: { position: "absolute", left: 0, right: 0, bottom: 0, height: "55%" },
  info: { position: "absolute", left: 0, right: 0, bottom: 0, padding: spacing.lg, gap: spacing.xs },
  demo: { alignSelf: "flex-start", backgroundColor: "rgba(255,255,255,0.22)", paddingHorizontal: 8, paddingVertical: 3, borderRadius: radii.pill },
  nameRow: { flexDirection: "row", alignItems: "center", gap: spacing.xs, justifyContent: "space-between" },
  metaRow: { flexDirection: "row", alignItems: "center", gap: spacing.sm, flexWrap: "wrap" },
  meta: { flexDirection: "row", alignItems: "center", gap: 4 },
  activeDot: { width: 8, height: 8, borderRadius: 4 },
  bio: { opacity: 0.92 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 6, marginTop: 2 },
  chip: { backgroundColor: "rgba(255,255,255,0.18)", paddingHorizontal: 10, paddingVertical: 4, borderRadius: radii.pill }
});
