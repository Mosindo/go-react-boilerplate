import React, { useState } from "react";
import { Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import type { Photo } from "../../api/types";
import { RemoteImage } from "../../ui";

type Props = { photos: Photo[]; name: string; style?: StyleProp<ViewStyle>; priority?: "high" | "normal" };

/** Tap the left/right half to browse photos; progress segments on top. */
export function PhotoCarousel({ photos, name, style, priority }: Props) {
  const [index, setIndex] = useState(0);
  const current = photos[Math.min(index, Math.max(0, photos.length - 1))];
  return (
    <View style={[styles.wrap, style]}>
      <RemoteImage
        accessibilityLabel={`Photo ${index + 1} sur ${photos.length} de ${name}`}
        priority={priority}
        style={StyleSheet.absoluteFill}
        url={current?.url}
      />
      {photos.length > 1 ? (
        <>
          <View pointerEvents="none" style={styles.segments}>
            {photos.map((p, i) => (
              <View key={p.id} style={[styles.segment, { opacity: i === index ? 1 : 0.4 }]} />
            ))}
          </View>
          <View style={styles.zones}>
            <Pressable
              accessibilityLabel="Photo précédente"
              accessibilityRole="button"
              onPress={() => setIndex((i) => Math.max(0, i - 1))}
              style={styles.zone}
            />
            <Pressable
              accessibilityLabel="Photo suivante"
              accessibilityRole="button"
              onPress={() => setIndex((i) => Math.min(photos.length - 1, i + 1))}
              style={styles.zone}
            />
          </View>
        </>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { overflow: "hidden" },
  segments: { position: "absolute", top: 10, left: 10, right: 10, flexDirection: "row", gap: 4 },
  segment: { flex: 1, height: 3, borderRadius: 2, backgroundColor: "#FFFFFF" },
  zones: { ...StyleSheet.absoluteFillObject, flexDirection: "row" },
  zone: { flex: 1 }
});
