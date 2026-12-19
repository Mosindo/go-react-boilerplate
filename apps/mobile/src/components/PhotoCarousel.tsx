import React, { useState } from "react";
import { Pressable, StyleSheet, View, type ViewStyle } from "react-native";
import { Image } from "expo-image";
import type { Photo } from "../api/types";
import { absoluteUrl } from "../config";
import { useTheme } from "../theme";

type Props = {
  photos: Photo[];
  name: string;
  style?: ViewStyle;
  children?: React.ReactNode;
};

/** Tap the left/right half of the picture to browse photos. */
export function PhotoCarousel({ photos, name, style, children }: Props) {
  const { colors } = useTheme();
  const [index, setIndex] = useState(0);
  const current = photos[Math.min(index, photos.length - 1)];
  const go = (delta: number) => setIndex((i) => Math.max(0, Math.min(photos.length - 1, i + delta)));

  return (
    <View style={[styles.wrap, { backgroundColor: colors.surfaceMuted }, style]}>
      {current ? (
        <Image
          source={{ uri: absoluteUrl(current.url), cacheKey: current.id }}
          style={StyleSheet.absoluteFill}
          contentFit="cover"
          transition={120}
          accessibilityLabel={`Photo ${index + 1} sur ${photos.length} de ${name}`}
        />
      ) : null}
      {/* Prefetch the next photo so browsing feels instant. */}
      {photos[index + 1] ? (
        <Image
          source={{ uri: absoluteUrl(photos[index + 1].url), cacheKey: photos[index + 1].id }}
          style={styles.hidden}
        />
      ) : null}
      {photos.length > 1 ? (
        <>
          <View style={styles.segments} pointerEvents="none">
            {photos.map((p, i) => (
              <View
                key={p.id}
                style={[styles.segment, { backgroundColor: i === index ? "#FFFFFF" : "rgba(255,255,255,0.4)" }]}
              />
            ))}
          </View>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Photo précédente"
            style={[styles.zone, styles.left]}
            onPress={() => go(-1)}
          />
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Photo suivante"
            style={[styles.zone, styles.right]}
            onPress={() => go(1)}
          />
        </>
      ) : null}
      {children}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { overflow: "hidden" },
  hidden: { width: 1, height: 1, opacity: 0, position: "absolute" },
  segments: { position: "absolute", top: 10, left: 10, right: 10, flexDirection: "row", gap: 4, zIndex: 2 },
  segment: { flex: 1, height: 3, borderRadius: 2 },
  zone: { position: "absolute", top: 0, bottom: "35%", width: "50%", zIndex: 1 },
  left: { left: 0 },
  right: { right: 0 }
});
