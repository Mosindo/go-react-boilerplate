import React, { useState } from "react";
import { Pressable, StyleSheet, View, useWindowDimensions } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { PublicProfile } from "../../api/types";
import { distanceLabel, genderLabels } from "../../lib/format";
import { useTheme } from "../../theme";
import { Chip, Photo, Text } from "../../ui";

/** Full profile: photo carousel + all public information. */
export function ProfileDetails({ profile, sharedInterestIds }: { profile: PublicProfile; sharedInterestIds?: Set<number> }) {
  const { colors, radii } = useTheme();
  const { width } = useWindowDimensions();
  const [index, setIndex] = useState(0);
  const photo = profile.photos[index];
  const photoWidth = Math.min(width - 40, 520);
  const distance = distanceLabel(profile.distanceKm);

  return (
    <View style={styles.wrap}>
      <View style={[styles.photoWrap, { width: photoWidth, height: photoWidth * (4 / 3), borderRadius: radii.xl }]}>
        <Photo
          accessibilityLabel={`Photo ${index + 1} de ${profile.firstName}`}
          photo={photo}
          priority="high"
          style={StyleSheet.absoluteFill}
        />
        {profile.photos.length > 1 ? (
          <>
            <View style={styles.dots}>
              {profile.photos.map((p, i) => (
                <View key={p.id} style={[styles.dot, { backgroundColor: i === index ? "#fff" : "rgba(255,255,255,0.45)" }]} />
              ))}
            </View>
            <Pressable
              accessibilityLabel="Photo précédente"
              onPress={() => setIndex((i) => Math.max(0, i - 1))}
              style={[styles.half, { left: 0 }]}
            />
            <Pressable
              accessibilityLabel="Photo suivante"
              onPress={() => setIndex((i) => Math.min(profile.photos.length - 1, i + 1))}
              style={[styles.half, { right: 0 }]}
            />
          </>
        ) : null}
        {profile.isDemo ? (
          <View style={[styles.demo, { backgroundColor: colors.scrim }]}>
            <Text style={{ color: "#fff" }} variant="caption">
              Profil de démonstration
            </Text>
          </View>
        ) : null}
      </View>

      <View style={styles.info}>
        <Text variant="title">
          {profile.firstName}, {profile.age}
        </Text>
        <View style={styles.meta}>
          <Meta icon="person-outline" text={genderLabels[profile.gender]} />
          {profile.jobTitle ? <Meta icon="briefcase-outline" text={profile.jobTitle} /> : null}
          {profile.city ? <Meta icon="business-outline" text={profile.city} /> : null}
          {distance ? <Meta icon="location-outline" text={distance} /> : null}
        </View>
        {profile.bio ? (
          <View style={[styles.block, { backgroundColor: colors.surface, borderColor: colors.border, borderRadius: radii.lg }]}>
            <Text tone="muted" variant="label">
              À propos
            </Text>
            <Text>{profile.bio}</Text>
          </View>
        ) : null}
        {profile.interests.length > 0 ? (
          <View style={styles.interests}>
            <Text tone="muted" variant="label">
              Centres d’intérêt
            </Text>
            <View style={styles.chips}>
              {profile.interests.map((i) => (
                <Chip highlight={sharedInterestIds?.has(i.id)} key={i.id} label={i.label} />
              ))}
            </View>
          </View>
        ) : null}
      </View>
    </View>
  );
}

function Meta({ icon, text }: { icon: keyof typeof Ionicons.glyphMap; text: string }) {
  const { colors } = useTheme();
  return (
    <View style={styles.metaItem}>
      <Ionicons color={colors.textMuted} name={icon} size={16} />
      <Text tone="muted">{text}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: {
    gap: 18,
    alignItems: "center"
  },
  photoWrap: {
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
  half: {
    position: "absolute",
    top: 0,
    bottom: 0,
    width: "50%"
  },
  demo: {
    position: "absolute",
    right: 12,
    bottom: 12,
    paddingHorizontal: 10,
    paddingVertical: 4,
    borderRadius: 999
  },
  info: {
    width: "100%",
    gap: 14
  },
  meta: {
    gap: 6
  },
  metaItem: {
    flexDirection: "row",
    alignItems: "center",
    gap: 8
  },
  block: {
    padding: 16,
    gap: 6,
    borderWidth: 1
  },
  interests: {
    gap: 8
  },
  chips: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: 8
  }
});
