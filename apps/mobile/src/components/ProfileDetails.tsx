import React from "react";
import { StyleSheet, View, useWindowDimensions } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import type { Interest, Photo, RelationshipGoal } from "../api/types";
import { useTheme } from "../theme";
import { Chip, ChipGroup, Text } from "../ui";
import { distanceLabel, goalLabel } from "../utils/format";
import { PhotoCarousel } from "./PhotoCarousel";

export type ProfileLike = {
  firstName: string;
  age: number;
  bio: string;
  city: string;
  jobTitle: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal | null;
  interests: Interest[];
  photos: Photo[];
  distanceKm?: number | null;
  likedYou?: boolean;
};

function Fact({ icon, label }: { icon: keyof typeof Ionicons.glyphMap; label: string }) {
  const theme = useTheme();
  return (
    <View style={styles.fact}>
      <Ionicons color={theme.colors.textMuted} name={icon} size={17} />
      <Text color="textMuted">{label}</Text>
    </View>
  );
}

/** Full, scrollable profile body shared by the detail screen and the own-profile preview. */
export function ProfileDetails({ profile }: { profile: ProfileLike }) {
  const theme = useTheme();
  const { width } = useWindowDimensions();
  const photoWidth = Math.min(width, 560) - 40;
  const goal = goalLabel(profile.relationshipGoal);
  const distance = distanceLabel(profile.distanceKm ?? null);

  return (
    <View style={styles.wrap}>
      <PhotoCarousel
        name={profile.firstName}
        photos={profile.photos}
        style={{ width: photoWidth, height: photoWidth * 1.25, borderRadius: theme.radii.lg }}
      />
      <View style={styles.header}>
        <Text variant="title">
          {profile.firstName}, {profile.age}
        </Text>
        {profile.likedYou ? (
          <View style={[styles.liked, { backgroundColor: theme.colors.accentSoft }]}>
            <Ionicons color={theme.colors.accent} name="heart" size={14} />
            <Text color="accent" variant="label">
              Vous a liké
            </Text>
          </View>
        ) : null}
      </View>
      <View style={styles.facts}>
        {distance ? <Fact icon="navigate-outline" label={distance} /> : null}
        {profile.city ? <Fact icon="location-outline" label={profile.city} /> : null}
        {profile.jobTitle ? <Fact icon="briefcase-outline" label={profile.jobTitle} /> : null}
        {profile.heightCm ? <Fact icon="resize-outline" label={`${profile.heightCm} cm`} /> : null}
        {goal ? <Fact icon="heart-outline" label={goal} /> : null}
      </View>
      {profile.bio ? (
        <View style={styles.section}>
          <Text color="accent" variant="eyebrow">
            À propos
          </Text>
          <Text>{profile.bio}</Text>
        </View>
      ) : null}
      {profile.interests.length > 0 ? (
        <View style={styles.section}>
          <Text color="accent" variant="eyebrow">
            Centres d&apos;intérêt
          </Text>
          <ChipGroup>
            {profile.interests.map((interest) => (
              <Chip key={interest.id} label={interest.label} />
            ))}
          </ChipGroup>
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: 16 },
  header: { flexDirection: "row", alignItems: "center", gap: 12, flexWrap: "wrap" },
  liked: { flexDirection: "row", alignItems: "center", gap: 6, paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999 },
  facts: { gap: 8 },
  fact: { flexDirection: "row", alignItems: "center", gap: 8 },
  section: { gap: 8 }
});
