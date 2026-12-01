import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { LinearGradient } from "expo-linear-gradient";
import type { ProfileCard } from "../../api/types";
import { formatDistance } from "../../lib/format";
import { goalOptions } from "../../lib/labels";
import { useStyles } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Photo, Text } from "../../ui";

type Props = {
  profile: ProfileCard;
  onOpen?: () => void;
  sharedSlugs?: Set<string>;
};

/** Full-bleed card with tap-to-browse photos and key facts. */
export function ProfileCardView({ profile, onOpen, sharedSlugs }: Props) {
  const styles = useStyles(makeStyles);
  const [index, setIndex] = useState(0);
  const photos = profile.photos;
  const photo = photos[Math.min(index, photos.length - 1)];
  const distance = formatDistance(profile.distanceKm);
  const goal = goalOptions.find((g) => g.value === profile.relationshipGoal);
  const shared = profile.interests.filter((i) => sharedSlugs?.has(i.slug));

  return (
    <View style={styles.card} testID={`card-${profile.userId}`}>
      <Photo
        accessibilityLabel={`Photo de ${profile.firstName}`}
        priority="high"
        style={StyleSheet.absoluteFill}
        url={photo?.url}
      />

      {photos.length > 1 ? (
        <View style={styles.progress}>
          {photos.map((p, i) => (
            <View key={p.id} style={[styles.progressBar, i === index ? styles.progressActive : null]} />
          ))}
        </View>
      ) : null}

      <View style={styles.tapZones}>
        <Pressable
          accessibilityLabel="Photo précédente"
          onPress={() => setIndex((i) => Math.max(0, i - 1))}
          style={styles.zone}
        />
        <Pressable
          accessibilityLabel="Photo suivante"
          onPress={() => setIndex((i) => Math.min(photos.length - 1, i + 1))}
          style={styles.zone}
        />
      </View>

      <View pointerEvents="box-none" style={styles.info}>
        <LinearGradient
          colors={["rgba(16,8,12,0)", "rgba(16,8,12,0.55)", "rgba(16,8,12,0.85)"]}
          pointerEvents="none"
          style={styles.fade}
        />
        <View pointerEvents="box-none" style={styles.infoContent}>
          <View style={styles.nameRow}>
            <Text style={styles.onPhoto} variant="title">
              {profile.firstName}, {profile.age}
            </Text>
            {onOpen ? (
              <Pressable
                accessibilityLabel={`Voir le profil de ${profile.firstName}`}
                accessibilityRole="button"
                hitSlop={10}
                onPress={onOpen}
                testID="card-open"
              >
                <Ionicons color="#FFFFFF" name="information-circle" size={30} />
              </Pressable>
            ) : null}
          </View>
          {profile.occupation ? <Text style={styles.onPhotoMuted}>{profile.occupation}</Text> : null}
          <View style={styles.metaRow}>
            {distance ? (
              <View style={styles.meta}>
                <Ionicons color="#FFFFFF" name="location-outline" size={15} />
                <Text style={styles.onPhotoMuted} variant="caption">
                  {distance}
                </Text>
              </View>
            ) : null}
            {goal ? (
              <View style={styles.meta}>
                <Text style={styles.onPhotoMuted} variant="caption">
                  {goal.emoji} {goal.label}
                </Text>
              </View>
            ) : null}
          </View>
          {profile.bio ? (
            <Text numberOfLines={2} style={styles.onPhotoMuted} variant="caption">
              {profile.bio}
            </Text>
          ) : null}
          {shared.length > 0 ? (
            <Text style={styles.onPhoto} variant="caption">
              ✨ En commun : {shared.map((s) => s.label).join(", ")}
            </Text>
          ) : null}
        </View>
      </View>
    </View>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    card: {
      flex: 1,
      borderRadius: t.radius.xl,
      overflow: "hidden",
      backgroundColor: t.colors.surfaceAlt,
      shadowColor: t.colors.shadow,
      shadowOpacity: 0.18,
      shadowRadius: 22,
      shadowOffset: { width: 0, height: 10 },
      elevation: 6
    },
    progress: { position: "absolute", top: 10, left: 12, right: 12, flexDirection: "row", gap: 4 },
    progressBar: { flex: 1, height: 3, borderRadius: 2, backgroundColor: "rgba(255,255,255,0.4)" },
    progressActive: { backgroundColor: "#FFFFFF" },
    tapZones: { ...StyleSheet.absoluteFillObject, flexDirection: "row", bottom: 140 },
    zone: { flex: 1 },
    info: { position: "absolute", left: 0, right: 0, bottom: 0 },
    fade: { position: "absolute", left: 0, right: 0, bottom: 0, top: -90 },
    infoContent: { padding: t.spacing.lg, gap: 4 },
    nameRow: { flexDirection: "row", alignItems: "center", justifyContent: "space-between" },
    metaRow: { flexDirection: "row", flexWrap: "wrap", gap: t.spacing.sm },
    meta: { flexDirection: "row", alignItems: "center", gap: 4 },
    onPhoto: { color: "#FFFFFF" },
    onPhotoMuted: { color: "rgba(255,255,255,0.88)" }
  });
