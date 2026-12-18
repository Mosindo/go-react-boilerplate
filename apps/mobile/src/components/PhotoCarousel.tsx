import React, { useState } from "react";
import { Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { Image } from "expo-image";
import { mediaUrl } from "../api/client";
import type { Photo } from "../api/types";
import { colors, radii, spacing } from "../shared/ui";

type Props = {
  photos: Photo[];
  name: string;
  style?: StyleProp<ViewStyle>;
  rounded?: boolean;
  children?: React.ReactNode;
};

// Tap the left/right half of the picture to browse, like a story viewer.
export function PhotoCarousel({ photos, name, style, rounded = true, children }: Props) {
  const [index, setIndex] = useState(0);
  const safeIndex = Math.min(index, Math.max(0, photos.length - 1));
  const current = photos[safeIndex];
  return (
    <View style={[styles.wrap, rounded ? styles.rounded : null, style]}>
      {current ? (
        <Image
          accessibilityLabel={`Photo ${safeIndex + 1} sur ${photos.length} de ${name}`}
          cachePolicy="memory-disk"
          contentFit="cover"
          recyclingKey={current.id}
          source={{ uri: mediaUrl(current.url) }}
          style={StyleSheet.absoluteFill}
          transition={120}
        />
      ) : null}
      {photos.length > 1 ? (
        <>
          <View style={styles.bars}>
            {photos.map((p, i) => (
              <View key={p.id} style={[styles.bar, i === safeIndex ? styles.barActive : null]} />
            ))}
          </View>
          <View style={styles.hitAreas}>
            <Pressable
              accessibilityLabel="Photo précédente"
              accessibilityRole="button"
              onPress={() => setIndex(Math.max(0, safeIndex - 1))}
              style={styles.hit}
            />
            <Pressable
              accessibilityLabel="Photo suivante"
              accessibilityRole="button"
              onPress={() => setIndex(Math.min(photos.length - 1, safeIndex + 1))}
              style={styles.hit}
            />
          </View>
        </>
      ) : null}
      {children}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: {
    overflow: "hidden",
    backgroundColor: colors.surfaceMuted
  },
  rounded: {
    borderRadius: radii.xl
  },
  bars: {
    position: "absolute",
    top: spacing.sm,
    left: spacing.md,
    right: spacing.md,
    flexDirection: "row",
    gap: 4,
    zIndex: 2
  },
  bar: {
    flex: 1,
    height: 3,
    borderRadius: 2,
    backgroundColor: "rgba(255,255,255,0.35)"
  },
  barActive: {
    backgroundColor: colors.white
  },
  hitAreas: {
    ...StyleSheet.absoluteFillObject,
    flexDirection: "row",
    zIndex: 1
  },
  hit: {
    flex: 1
  }
});
