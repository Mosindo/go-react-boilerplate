import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { LinearGradient } from "expo-linear-gradient";
import { mediaUrl } from "../../api/config";
import type { ProfileCard } from "../../api/types";
import { formatDistance } from "../../lib/format";
import { useTheme } from "../../theme";
import { Icon, IconButton, Text } from "../../ui";

/** Full-bleed photo card used in discovery. Tap left/right to browse photos. */
export function ProfileCardView({ card, onInfo }: { card: ProfileCard; onInfo?: () => void }) {
  const { colors, radii, shadow } = useTheme();
  const [index, setIndex] = useState(0);
  const photos = card.photos;
  const photo = photos[Math.min(index, photos.length - 1)];
  const distance = formatDistance(card.distanceKm);
  const subtitle = [card.jobTitle, distance].filter(Boolean).join(" · ");

  return (
    <View style={[styles.card, shadow.floating, { borderRadius: radii.xl, backgroundColor: colors.surfaceMuted }]}>
      {photo ? (
        <Image
          source={{ uri: mediaUrl(photo.url) }}
          style={StyleSheet.absoluteFill}
          contentFit="cover"
          transition={120}
          cachePolicy="memory-disk"
          accessibilityLabel={`Photo ${index + 1} de ${card.firstName}`}
        />
      ) : null}
      {photos.length > 1 ? (
        <View style={styles.bars} pointerEvents="none">
          {photos.map((p, i) => (
            <View key={p.id} style={[styles.bar, { backgroundColor: i === index ? "#FFFFFF" : "rgba(255,255,255,0.4)" }]} />
          ))}
        </View>
      ) : null}
      <View style={styles.tapZones}>
        <Pressable
          style={styles.flex}
          accessibilityLabel="Photo précédente"
          onPress={() => setIndex((i) => Math.max(0, i - 1))}
        />
        <Pressable
          style={styles.flex}
          accessibilityLabel="Photo suivante"
          onPress={() => setIndex((i) => Math.min(photos.length - 1, i + 1))}
        />
      </View>
      {card.isDemo ? (
        <View style={[styles.demo, { backgroundColor: colors.goldSoft }]}>
          <Text variant="caption" weight="700" style={{ color: colors.text }}>
            Profil de démonstration
          </Text>
        </View>
      ) : null}
      <LinearGradient
        colors={["transparent", "rgba(15,8,10,0.55)", "rgba(15,8,10,0.92)"]}
        style={[styles.info, { borderBottomLeftRadius: radii.xl, borderBottomRightRadius: radii.xl }]}
        pointerEvents="box-none"
      >
        <View style={styles.infoRow} pointerEvents="box-none">
          <View style={styles.flex} pointerEvents="none">
            <Text variant="title" style={styles.white} numberOfLines={1}>
              {card.firstName}, {card.age}
            </Text>
            {subtitle ? (
              <Text variant="body" style={styles.whiteMuted} numberOfLines={1}>
                {subtitle}
              </Text>
            ) : null}
            {card.sharedInterests > 0 ? (
              <View style={styles.shared}>
                <Icon name="sparkles" size={14} color={colors.gold} />
                <Text variant="caption" weight="600" style={{ color: colors.gold }}>
                  {card.sharedInterests} centre{card.sharedInterests > 1 ? "s" : ""} d’intérêt en commun
                </Text>
              </View>
            ) : null}
          </View>
          {onInfo ? (
            <IconButton icon="information" label={`Voir le profil de ${card.firstName}`} variant="surface" size={40} onPress={onInfo} testID="card-info" />
          ) : null}
        </View>
      </LinearGradient>
    </View>
  );
}

const styles = StyleSheet.create({
  card: { flex: 1, overflow: "hidden" },
  flex: { flex: 1 },
  bars: { position: "absolute", top: 10, left: 12, right: 12, flexDirection: "row", gap: 4, zIndex: 2 },
  bar: { flex: 1, height: 3, borderRadius: 2 },
  tapZones: { ...StyleSheet.absoluteFillObject, flexDirection: "row" },
  demo: { position: "absolute", top: 22, left: 12, paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999 },
  info: { position: "absolute", left: 0, right: 0, bottom: 0, paddingTop: 80, paddingHorizontal: 18, paddingBottom: 18 },
  infoRow: { flexDirection: "row", alignItems: "flex-end", gap: 12 },
  white: { color: "#FFFFFF" },
  whiteMuted: { color: "rgba(255,255,255,0.85)" },
  shared: { flexDirection: "row", alignItems: "center", gap: 6, marginTop: 6 }
});
