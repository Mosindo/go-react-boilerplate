import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { LinearGradient } from "expo-linear-gradient";
import { Ionicons } from "@expo/vector-icons";
import type { ProfileCard } from "../../api/types";
import { radii, spacing } from "../../theme";
import { Photo, Text } from "../../ui";
import { formatDistance } from "../../utils/format";

type Props = {
  profile: ProfileCard;
  onOpenDetails?: () => void;
};

/** Full-bleed card: tap left/right to browse photos, tap the info area for details. */
export function ProfileCardView({ profile, onOpenDetails }: Props) {
  const [index, setIndex] = useState(0);
  const photos = profile.photos;
  const photo = photos[Math.min(index, photos.length - 1)];
  const distance = formatDistance(profile.distanceKm);
  const meta = [profile.jobTitle, profile.city || distance].filter(Boolean).join(" · ");

  return (
    <View style={styles.card}>
      <Photo url={photo?.url} style={StyleSheet.absoluteFill} accessibilityLabel={`Photo de ${profile.firstName}`} />
      {photos.length > 1 ? (
        <View style={styles.dots} pointerEvents="none">
          {photos.map((p, i) => (
            <View key={p.id} style={[styles.dot, { backgroundColor: i === index ? "#FFFFFF" : "rgba(255,255,255,0.35)" }]} />
          ))}
        </View>
      ) : null}
      <View style={styles.tapZones}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Photo précédente"
          style={styles.flex}
          onPress={() => setIndex((i) => Math.max(0, i - 1))}
        />
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Photo suivante"
          style={styles.flex}
          onPress={() => setIndex((i) => Math.min(photos.length - 1, i + 1))}
        />
      </View>
      <LinearGradient colors={["transparent", "rgba(10,8,12,0.88)"]} style={styles.gradient} pointerEvents="none" />
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={`Voir le profil complet de ${profile.firstName}`}
        onPress={onOpenDetails}
        style={styles.info}
      >
        <View style={styles.nameRow}>
          <Text variant="title" tone="inverse" numberOfLines={1} style={styles.name}>
            {profile.firstName}, {profile.age}
          </Text>
          {profile.isDemo ? (
            <View style={styles.demo}>
              <Text variant="caption" tone="inverse" weight="700">
                DÉMO
              </Text>
            </View>
          ) : null}
          {onOpenDetails ? <Ionicons name="information-circle-outline" size={26} color="#FFFFFF" /> : null}
        </View>
        {meta ? (
          <Text tone="inverse" style={styles.meta} numberOfLines={1}>
            {meta}
          </Text>
        ) : null}
        {profile.city && distance ? (
          <Text variant="caption" tone="inverse" style={styles.meta}>
            {distance}
          </Text>
        ) : null}
        {profile.interests.length > 0 ? (
          <View style={styles.tags}>
            {profile.interests.slice(0, 3).map((interest) => (
              <View key={interest.slug} style={styles.tag}>
                <Text variant="caption" tone="inverse" weight="600">
                  {interest.label}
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
  flex: { flex: 1 },
  card: { flex: 1, borderRadius: radii.xl, overflow: "hidden", backgroundColor: "#25202B" },
  dots: { position: "absolute", top: spacing.sm, left: spacing.md, right: spacing.md, flexDirection: "row", gap: 4, zIndex: 2 },
  dot: { flex: 1, height: 3, borderRadius: 2 },
  tapZones: { ...StyleSheet.absoluteFillObject, flexDirection: "row", bottom: "35%" },
  gradient: { position: "absolute", left: 0, right: 0, bottom: 0, height: "50%" },
  info: { position: "absolute", left: 0, right: 0, bottom: 0, padding: spacing.lg, gap: 4 },
  nameRow: { flexDirection: "row", alignItems: "center", gap: spacing.xs },
  name: { flexShrink: 1 },
  meta: { opacity: 0.9 },
  demo: { backgroundColor: "rgba(201,167,235,0.85)", borderRadius: radii.pill, paddingHorizontal: 8, paddingVertical: 2 },
  tags: { flexDirection: "row", flexWrap: "wrap", gap: 6, marginTop: spacing.xs },
  tag: { backgroundColor: "rgba(255,255,255,0.18)", borderRadius: radii.pill, paddingHorizontal: 10, paddingVertical: 4 }
});
