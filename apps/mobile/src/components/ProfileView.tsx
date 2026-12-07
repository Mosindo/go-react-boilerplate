import { Ionicons } from "@expo/vector-icons";
import { Image } from "expo-image";
import React, { useState } from "react";
import { Pressable, StyleSheet, View, useWindowDimensions } from "react-native";
import type { ProfileCard } from "../api/types";
import { formatDistance, genderLabels, goalLabels } from "../lib/format";
import { useTheme } from "../theme/ThemeProvider";
import { Chip, Text } from "../ui";

/** Full read-only profile: photo carousel then details. */
export function ProfileView({ profile }: { profile: ProfileCard }) {
  const { colors, radii, spacing } = useTheme();
  const { width } = useWindowDimensions();
  const [index, setIndex] = useState(0);
  const photo = profile.photos[index];
  const distance = formatDistance(profile.distanceKm);
  const imageWidth = Math.min(width - spacing.lg * 2, 560);

  return (
    <View style={{ gap: spacing.lg }}>
      <View style={[styles.photo, { width: imageWidth, borderRadius: radii.lg, backgroundColor: colors.surfaceAlt }]}>
        {photo ? (
          <Image
            source={{ uri: photo.url }}
            style={StyleSheet.absoluteFill}
            contentFit="cover"
            transition={150}
            accessibilityLabel={`Photo de ${profile.firstName}`}
          />
        ) : null}
        {profile.photos.length > 1 ? (
          <>
            <View style={styles.bars}>
              {profile.photos.map((p, i) => (
                <View key={p.id} style={[styles.bar, { backgroundColor: i === index ? "#fff" : "rgba(255,255,255,0.4)" }]} />
              ))}
            </View>
            <Pressable
              accessibilityLabel="Photo précédente"
              style={[styles.zone, { left: 0 }]}
              onPress={() => setIndex((i) => Math.max(0, i - 1))}
            />
            <Pressable
              accessibilityLabel="Photo suivante"
              style={[styles.zone, { right: 0 }]}
              onPress={() => setIndex((i) => Math.min(profile.photos.length - 1, i + 1))}
            />
          </>
        ) : null}
      </View>

      <View style={{ gap: spacing.xs }}>
        <Text variant="display">
          {profile.firstName}, {profile.age}
        </Text>
        <Meta icon="person-outline" label={genderLabels[profile.gender]} />
        {profile.jobTitle ? <Meta icon="briefcase-outline" label={profile.jobTitle} /> : null}
        {profile.city ? <Meta icon="home-outline" label={profile.city} /> : null}
        {distance ? <Meta icon="location-outline" label={distance} /> : null}
        <Meta icon="heart-outline" label={goalLabels[profile.relationshipGoal]} />
      </View>

      {profile.bio ? (
        <View style={{ gap: spacing.xs }}>
          <Text variant="heading">À propos</Text>
          <Text tone="muted">{profile.bio}</Text>
        </View>
      ) : null}

      {profile.interests.length > 0 ? (
        <View style={{ gap: spacing.sm }}>
          <Text variant="heading">Centres d’intérêt</Text>
          <View style={styles.chips}>
            {profile.interests.map((i) => (
              <Chip key={i.id} label={i.shared ? `${i.label} · en commun` : i.label} highlight={i.shared} />
            ))}
          </View>
        </View>
      ) : null}
    </View>
  );
}

function Meta({ icon, label }: { icon: keyof typeof Ionicons.glyphMap; label: string }) {
  const { colors } = useTheme();
  return (
    <View style={styles.meta}>
      <Ionicons name={icon} size={17} color={colors.textMuted} />
      <Text tone="muted">{label}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  photo: { aspectRatio: 4 / 5, overflow: "hidden", alignSelf: "center" },
  bars: { position: "absolute", top: 10, left: 10, right: 10, flexDirection: "row", gap: 4, zIndex: 2 },
  bar: { flex: 1, height: 3, borderRadius: 2 },
  zone: { position: "absolute", top: 0, bottom: 0, width: "40%" },
  meta: { flexDirection: "row", alignItems: "center", gap: 8 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
