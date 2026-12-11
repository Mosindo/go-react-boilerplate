import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { mediaUrl } from "../../api/config";
import { GENDER_LABELS, type PublicProfile } from "../../api/types";
import { Badge, Chip, Text, colors, radii, spacing } from "../../shared/ui";

export function distanceLabel(distanceKm: number | null): string | null {
  if (distanceKm === null) {
    return null;
  }
  return distanceKm <= 1 ? "À moins de 2 km" : `À environ ${distanceKm} km`;
}

/** Photo with tap zones to browse the gallery, plus progress indicators. */
export function PhotoCarousel({ fill = false, photos, rounded = true }: { photos: PublicProfile["photos"]; rounded?: boolean; fill?: boolean }) {
  const [index, setIndex] = useState(0);
  const current = photos[Math.min(index, photos.length - 1)];
  const uri = mediaUrl(current?.url);
  return (
    <View style={[styles.carousel, fill ? styles.fill : styles.portrait, rounded ? styles.rounded : null]}>
      {uri ? (
        <Image accessibilityLabel={`Photo ${index + 1} sur ${photos.length}`} cachePolicy="memory-disk" contentFit="cover" source={{ uri }} style={StyleSheet.absoluteFill} transition={120} />
      ) : (
        <View style={[StyleSheet.absoluteFill, styles.placeholder]}>
          <Ionicons color={colors.textSubtle} name="image-outline" size={48} />
        </View>
      )}
      {photos.length > 1 ? (
        <>
          <View style={styles.indicators}>
            {photos.map((p, i) => (
              <View key={p.id} style={[styles.indicator, i === index ? styles.indicatorActive : null]} />
            ))}
          </View>
          <Pressable accessibilityLabel="Photo précédente" onPress={() => setIndex((i) => Math.max(0, i - 1))} style={[styles.zone, styles.zoneLeft]} />
          <Pressable accessibilityLabel="Photo suivante" onPress={() => setIndex((i) => Math.min(photos.length - 1, i + 1))} style={[styles.zone, styles.zoneRight]} />
        </>
      ) : null}
    </View>
  );
}

/** Full profile: gallery, essentials, bio and interests (shared ones highlighted). */
export function ProfileDetails({ profile }: { profile: PublicProfile }) {
  const distance = distanceLabel(profile.distanceKm);
  const facts = [
    { icon: "person-outline" as const, label: GENDER_LABELS[profile.gender] },
    profile.jobTitle ? { icon: "briefcase-outline" as const, label: profile.jobTitle } : null,
    profile.heightCm ? { icon: "resize-outline" as const, label: `${profile.heightCm} cm` } : null,
    profile.city ? { icon: "home-outline" as const, label: profile.city } : null,
    distance ? { icon: "location-outline" as const, label: distance } : null
  ].filter(Boolean) as { icon: React.ComponentProps<typeof Ionicons>["name"]; label: string }[];

  return (
    <View style={styles.details}>
      <PhotoCarousel photos={profile.photos} />
      <View style={styles.headline}>
        <Text variant="title" weight="bold">
          {profile.firstName}, {profile.age}
        </Text>
        {profile.isDemo ? <Badge label="Profil de démonstration" /> : null}
      </View>
      <View style={styles.facts}>
        {facts.map((fact) => (
          <View key={fact.label} style={styles.fact}>
            <Ionicons color={colors.textMuted} name={fact.icon} size={16} />
            <Text tone="muted">{fact.label}</Text>
          </View>
        ))}
      </View>
      {profile.bio ? (
        <View style={styles.section}>
          <Text tone="muted" variant="eyebrow" weight="bold">
            À propos
          </Text>
          <Text>{profile.bio}</Text>
        </View>
      ) : null}
      {profile.interests.length > 0 ? (
        <View style={styles.section}>
          <Text tone="muted" variant="eyebrow" weight="bold">
            Centres d’intérêt
          </Text>
          <View style={styles.chips}>
            {profile.interests.map((interest) => (
              <Chip highlighted={interest.shared} key={interest.id} label={interest.shared ? `${interest.label} · en commun` : interest.label} />
            ))}
          </View>
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  carousel: {
    overflow: "hidden",
    backgroundColor: colors.surface
  },
  portrait: {
    width: "100%",
    aspectRatio: 3 / 4
  },
  fill: {
    ...StyleSheet.absoluteFillObject
  },
  rounded: {
    borderRadius: radii.xl
  },
  placeholder: {
    alignItems: "center",
    justifyContent: "center"
  },
  indicators: {
    position: "absolute",
    top: spacing.sm,
    left: spacing.sm,
    right: spacing.sm,
    flexDirection: "row",
    gap: 4
  },
  indicator: {
    flex: 1,
    height: 3,
    borderRadius: 2,
    backgroundColor: "rgba(255,255,255,0.35)"
  },
  indicatorActive: {
    backgroundColor: "#FFFFFF"
  },
  zone: {
    position: "absolute",
    top: 0,
    bottom: 0,
    width: "40%"
  },
  zoneLeft: {
    left: 0
  },
  zoneRight: {
    right: 0
  },
  details: {
    gap: spacing.lg
  },
  headline: {
    gap: spacing.xs,
    alignItems: "flex-start"
  },
  facts: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: spacing.md
  },
  fact: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.xxs
  },
  section: {
    gap: spacing.sm
  },
  chips: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: spacing.sm
  }
});
