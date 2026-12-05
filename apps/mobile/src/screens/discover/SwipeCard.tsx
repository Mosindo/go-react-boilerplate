import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { resolveMediaUrl } from "../../api/config";
import type { ProfileCard } from "../../api/types";
import { colors, radii, spacing } from "../../theme/tokens";
import { Chip, IconButton, Text } from "../../ui";
import { formatDistance } from "../../utils/format";

type Props = {
  card: ProfileCard;
  onOpen: () => void;
};

/** Visual card: tap left/right edges to browse photos, info button for the full profile. */
export function SwipeCard({ card, onOpen }: Props) {
  const [index, setIndex] = useState(0);
  const photo = card.photos[index] ?? card.photos[0];
  const distance = formatDistance(card.distanceKm);
  const step = (delta: number) => setIndex((i) => Math.min(card.photos.length - 1, Math.max(0, i + delta)));

  return (
    <View style={styles.card} testID={`card-${card.userId}`}>
      {photo ? (
        <Image
          source={{ uri: resolveMediaUrl(photo.url) }}
          style={StyleSheet.absoluteFill}
          contentFit="cover"
          transition={120}
          accessibilityLabel={`Photo ${index + 1} de ${card.firstName}`}
        />
      ) : null}
      <View style={styles.tapZones}>
        <Pressable style={styles.flex} onPress={() => step(-1)} accessibilityLabel="Photo précédente" />
        <Pressable style={styles.flex} onPress={() => step(1)} accessibilityLabel="Photo suivante" />
      </View>
      {card.photos.length > 1 ? (
        <View style={styles.bars} pointerEvents="none">
          {card.photos.map((p, i) => (
            <View key={p.id} style={[styles.bar, i === index ? styles.barActive : null]} />
          ))}
        </View>
      ) : null}
      {card.isDemo ? (
        <View style={styles.demo} pointerEvents="none">
          <Text variant="micro" tone="inverse">
            PROFIL DÉMO
          </Text>
        </View>
      ) : null}
      <View style={styles.info} pointerEvents="box-none">
        <View style={styles.scrim1} pointerEvents="none" />
        <View style={styles.scrim2} pointerEvents="none" />
        <View style={styles.infoContent} pointerEvents="box-none">
          <View style={styles.titleRow} pointerEvents="box-none">
            <View style={styles.flex} pointerEvents="none">
              <Text variant="title" testID="card-name">
                {card.firstName}, {card.age}
              </Text>
              {card.jobTitle ? <Text tone="muted">{card.jobTitle}</Text> : null}
              {distance ? (
                <View style={styles.meta}>
                  <Ionicons name="location-outline" size={14} color={colors.textMuted} />
                  <Text variant="caption" tone="muted">
                    {distance}
                  </Text>
                </View>
              ) : null}
            </View>
            <IconButton
              icon="information-circle-outline"
              label={`Voir le profil de ${card.firstName}`}
              onPress={onOpen}
              size={26}
              background={colors.scrim}
              testID="card-open"
            />
          </View>
          {card.interests.length > 0 ? (
            <View style={styles.chips} pointerEvents="none">
              {card.interests.slice(0, 4).map((i) => (
                <Chip key={i.slug} label={i.label} />
              ))}
            </View>
          ) : null}
        </View>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    flex: 1,
    borderRadius: radii.xl,
    overflow: "hidden",
    backgroundColor: colors.surfaceRaised,
    borderWidth: 1,
    borderColor: colors.border
  },
  flex: { flex: 1 },
  tapZones: { ...StyleSheet.absoluteFillObject, flexDirection: "row", bottom: "35%" },
  bars: { position: "absolute", top: spacing.xs, left: spacing.sm, right: spacing.sm, flexDirection: "row", gap: 4 },
  bar: { flex: 1, height: 3, borderRadius: 2, backgroundColor: "rgba(255,255,255,0.35)" },
  barActive: { backgroundColor: colors.white },
  demo: {
    position: "absolute",
    top: spacing.lg,
    left: spacing.sm,
    backgroundColor: colors.gold,
    borderRadius: radii.pill,
    paddingHorizontal: spacing.xs,
    paddingVertical: 2
  },
  info: { position: "absolute", left: 0, right: 0, bottom: 0 },
  scrim1: { ...StyleSheet.absoluteFillObject, top: -60, backgroundColor: "rgba(20,16,15,0.35)" },
  scrim2: { ...StyleSheet.absoluteFillObject, backgroundColor: "rgba(20,16,15,0.55)" },
  infoContent: { padding: spacing.lg, gap: spacing.sm },
  titleRow: { flexDirection: "row", alignItems: "flex-end", gap: spacing.sm },
  meta: { flexDirection: "row", alignItems: "center", gap: 4, marginTop: 2 },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 6 }
});
