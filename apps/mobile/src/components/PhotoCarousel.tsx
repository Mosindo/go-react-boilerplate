import React, { useState } from "react";
import { Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import type { Photo } from "../api/types";
import { RemoteImage } from "../ui";

type Props = {
  photos: Photo[];
  style?: StyleProp<ViewStyle>;
  children?: React.ReactNode;
  /** Disable taps (e.g. while the card is being dragged). */
  interactive?: boolean;
};

/** Photo viewer: tap the left/right half to browse, progress segments on top. */
export function PhotoCarousel({ photos, style, children, interactive = true }: Props) {
  const [index, setIndex] = useState(0);
  const current = photos[Math.min(index, photos.length - 1)];

  return (
    <View style={[styles.wrap, style]}>
      <RemoteImage
        uri={current?.url}
        cacheKey={current?.id}
        style={StyleSheet.absoluteFill}
        accessibilityLabel={`Photo ${index + 1} sur ${photos.length}`}
      />
      {photos.length > 1 ? (
        <View style={styles.segments} pointerEvents="none">
          {photos.map((p, i) => (
            <View key={p.id} style={[styles.segment, { backgroundColor: i === index ? "#FFFFFF" : "rgba(255,255,255,0.4)" }]} />
          ))}
        </View>
      ) : null}
      {interactive && photos.length > 1 ? (
        <View style={styles.zones}>
          <Pressable
            style={styles.zone}
            accessibilityRole="button"
            accessibilityLabel="Photo précédente"
            onPress={() => setIndex((i) => Math.max(0, i - 1))}
          />
          <Pressable
            style={styles.zone}
            accessibilityRole="button"
            accessibilityLabel="Photo suivante"
            onPress={() => setIndex((i) => Math.min(photos.length - 1, i + 1))}
          />
        </View>
      ) : null}
      {children}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { overflow: "hidden" },
  segments: { position: "absolute", top: 10, left: 10, right: 10, flexDirection: "row", gap: 4 },
  segment: { flex: 1, height: 3, borderRadius: 2 },
  zones: { ...StyleSheet.absoluteFillObject, flexDirection: "row", bottom: "35%" },
  zone: { flex: 1 }
});
