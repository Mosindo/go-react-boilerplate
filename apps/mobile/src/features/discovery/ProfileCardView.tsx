import React, { useState } from "react";
import { Image, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { mediaUrl } from "../../api/client";
import type { ProfileCard } from "../../api/types";
import { Text } from "../../components";
import { distanceLabel } from "../../domain/format";
import { useTheme } from "../../theme/ThemeProvider";

type Props = {
  card: ProfileCard;
  onOpenDetails: () => void;
  /** Background card: rendered for the visual stack only, hidden from assistive tech. */
  inert?: boolean;
};

/** Discovery card: photo carousel (tap left/right), essentials, interests. */
export function ProfileCardView({ card, onOpenDetails, inert }: Props) {
  const { colors, radii, spacing } = useTheme();
  const [photoIndex, setPhotoIndex] = useState(0);
  const [width, setWidth] = useState(1);
  const photo = card.photos[photoIndex] ?? card.photos[0];
  const distance = distanceLabel(card.distanceKm);

  const onTap = (x: number) => {
    if (card.photos.length < 2) return;
    setPhotoIndex((i) => (x < width / 2 ? Math.max(0, i - 1) : Math.min(card.photos.length - 1, i + 1)));
  };

  return (
    <View
      style={[styles.card, { borderRadius: radii.xl, backgroundColor: colors.surfaceMuted }]}
      onLayout={(e) => setWidth(e.nativeEvent.layout.width)}
      testID={inert ? undefined : "discovery-card"}
      aria-hidden={inert}
      accessibilityElementsHidden={inert}
      importantForAccessibility={inert ? "no-hide-descendants" : "auto"}
    >
      {photo ? (
        <Image
          source={{ uri: mediaUrl(photo.url) }}
          style={StyleSheet.absoluteFill}
          resizeMode="cover"
          accessibilityLabel={`Photo de ${card.firstName}`}
        />
      ) : null}
      {inert ? null : (
        <Pressable
          style={StyleSheet.absoluteFill}
          onPress={(e) => onTap(e.nativeEvent.locationX)}
          accessibilityRole="button"
          accessibilityLabel="Photo suivante"
        />
      )}
      {card.photos.length > 1 ? (
        <View style={[styles.dots, { top: spacing.sm, left: spacing.sm, right: spacing.sm }]} pointerEvents="none">
          {card.photos.map((p, i) => (
            <View key={p.id} style={[styles.dot, { backgroundColor: i === photoIndex ? "#FFFFFF" : "rgba(255,255,255,0.4)" }]} />
          ))}
        </View>
      ) : null}
      {card.isDemo ? (
        <View style={[styles.demo, { backgroundColor: colors.accent, top: spacing.lg, left: spacing.md }]} pointerEvents="none">
          <Text variant="micro" style={{ color: "#FFFFFF" }}>
            Profil démo
          </Text>
        </View>
      ) : null}
      <View style={[styles.info, { backgroundColor: colors.cardScrim, padding: spacing.lg }]}>
        <View style={styles.titleRow}>
          <View style={styles.flex}>
            <Text variant="title" style={styles.white} numberOfLines={1} testID="discovery-card-name">
              {card.firstName}, {card.age}
            </Text>
            {card.jobTitle ? (
              <Text variant="body" style={styles.whiteMuted} numberOfLines={1}>
                {card.jobTitle}
              </Text>
            ) : null}
            {distance || card.city ? (
              <View style={styles.metaRow}>
                <Ionicons name="location-outline" size={14} color="rgba(255,255,255,0.85)" />
                <Text variant="caption" style={[styles.whiteMuted, { marginLeft: 4 }]}>
                  {[distance, card.city].filter(Boolean).join(" · ")}
                </Text>
              </View>
            ) : null}
          </View>
          {inert ? null : (
            <Pressable
              onPress={onOpenDetails}
              accessibilityRole="button"
              accessibilityLabel={`Voir le profil complet de ${card.firstName}`}
              hitSlop={10}
              style={styles.infoButton}
              testID="discovery-open-profile"
            >
              <Ionicons name="information-circle-outline" size={30} color="#FFFFFF" />
            </Pressable>
          )}
        </View>
        {card.interests.length > 0 ? (
          <View style={[styles.interests, { marginTop: spacing.sm }]}>
            {card.interests.slice(0, 4).map((i) => (
              <View key={i.id} style={styles.interest}>
                <Text variant="caption" style={styles.white}>
                  {i.label}
                </Text>
              </View>
            ))}
          </View>
        ) : null}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  card: { flex: 1, overflow: "hidden" },
  flex: { flex: 1 },
  dots: { position: "absolute", flexDirection: "row" },
  dot: { flex: 1, height: 3, borderRadius: 2, marginHorizontal: 2 },
  demo: { position: "absolute", paddingHorizontal: 8, paddingVertical: 4, borderRadius: 8 },
  info: { position: "absolute", left: 0, right: 0, bottom: 0 },
  titleRow: { flexDirection: "row", alignItems: "flex-end" },
  metaRow: { flexDirection: "row", alignItems: "center", marginTop: 4 },
  white: { color: "#FFFFFF" },
  whiteMuted: { color: "rgba(255,255,255,0.85)" },
  infoButton: { marginLeft: 8 },
  interests: { flexDirection: "row", flexWrap: "wrap" },
  interest: {
    paddingHorizontal: 10,
    paddingVertical: 4,
    borderRadius: 999,
    backgroundColor: "rgba(255,255,255,0.18)",
    marginRight: 6,
    marginBottom: 6
  }
});
