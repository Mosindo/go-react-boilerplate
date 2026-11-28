import React, { useState } from "react";
import { Image, Pressable, StyleSheet, View, useWindowDimensions } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { resolveMediaUrl } from "../api/client";
import type { ProfileCard } from "../api/types";
import { Chip, Text, colors, layout, radii, spacing } from "../ui";
import { formatDistance, genderLabels } from "../utils/format";

/** Full profile: photo carousel (tap to browse), details and interests. */
export function ProfileView({ profile }: { profile: ProfileCard }) {
  const { width } = useWindowDimensions();
  const [index, setIndex] = useState(0);
  const photoWidth = Math.min(width, layout.maxContentWidth) - spacing.lg * 2;
  const photo = profile.photos[index];
  const distance = formatDistance(profile.distanceKm);

  return (
    <View style={styles.container}>
      <View style={[styles.photoFrame, { width: photoWidth, height: photoWidth * 1.25 }]}>
        {photo ? (
          <Image
            source={{ uri: resolveMediaUrl(photo.url) }}
            style={styles.photo}
            accessibilityLabel={`Photo ${index + 1} de ${profile.firstName}`}
          />
        ) : null}
        {profile.photos.length > 1 ? (
          <>
            <View style={styles.dots}>
              {profile.photos.map((p, i) => (
                <View key={p.id} style={[styles.dot, i === index ? styles.dotActive : null]} />
              ))}
            </View>
            <Pressable accessibilityLabel="Photo précédente" style={[styles.half, { left: 0 }]} onPress={() => setIndex((i) => Math.max(0, i - 1))} />
            <Pressable
              accessibilityLabel="Photo suivante"
              style={[styles.half, { right: 0 }]}
              onPress={() => setIndex((i) => Math.min(profile.photos.length - 1, i + 1))}
            />
          </>
        ) : null}
      </View>
      <View style={styles.header}>
        <Text variant="title">
          {profile.firstName}, {profile.age}
        </Text>
        {profile.isDemo ? (
          <View style={styles.demo}>
            <Text variant="overline" tone="accent">
              Profil de démonstration
            </Text>
          </View>
        ) : null}
      </View>
      <View style={styles.facts}>
        <Fact icon="person-outline" text={genderLabels[profile.gender]} />
        {profile.jobTitle ? <Fact icon="briefcase-outline" text={profile.jobTitle} /> : null}
        {profile.city ? <Fact icon="home-outline" text={profile.city} /> : null}
        {distance ? <Fact icon="location-outline" text={distance} /> : null}
      </View>
      {profile.bio ? (
        <View style={styles.section}>
          <Text variant="overline" tone="subtle">
            À propos
          </Text>
          <Text>{profile.bio}</Text>
        </View>
      ) : null}
      {profile.interests.length > 0 ? (
        <View style={styles.section}>
          <Text variant="overline" tone="subtle">
            Centres d’intérêt
          </Text>
          <View style={styles.chips}>
            {profile.interests.map((i) => (
              <Chip key={i.id} label={i.label} highlighted={i.shared} />
            ))}
          </View>
        </View>
      ) : null}
    </View>
  );
}

function Fact({ icon, text }: { icon: React.ComponentProps<typeof Ionicons>["name"]; text: string }) {
  return (
    <View style={styles.fact}>
      <Ionicons name={icon} size={16} color={colors.textMuted} />
      <Text tone="muted">{text}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { gap: spacing.md },
  photoFrame: { borderRadius: radii.lg, overflow: "hidden", backgroundColor: colors.surface, alignSelf: "center" },
  photo: { width: "100%", height: "100%" },
  dots: { position: "absolute", top: spacing.sm, left: spacing.sm, right: spacing.sm, flexDirection: "row", gap: 4 },
  dot: { flex: 1, height: 3, borderRadius: 2, backgroundColor: "rgba(255,255,255,0.35)" },
  dotActive: { backgroundColor: colors.white },
  half: { position: "absolute", top: 0, bottom: 0, width: "50%" },
  header: { gap: spacing.xs },
  demo: { alignSelf: "flex-start", backgroundColor: colors.accentSoft, borderRadius: radii.pill, paddingHorizontal: spacing.sm, paddingVertical: 2 },
  facts: { flexDirection: "row", flexWrap: "wrap", gap: spacing.md },
  fact: { flexDirection: "row", alignItems: "center", gap: 6 },
  section: { gap: spacing.xs },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
