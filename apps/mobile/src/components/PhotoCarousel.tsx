import React, { useState } from "react";
import { Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import type { Photo as PhotoDTO } from "../api/types";
import { Photo } from "../ui";

/** Tap left/right halves to browse photos; segmented progress on top. */
export function PhotoCarousel({
  photos,
  name,
  style,
  children
}: {
  photos: PhotoDTO[];
  name: string;
  style?: StyleProp<ViewStyle>;
  children?: React.ReactNode;
}) {
  const [index, setIndex] = useState(0);
  const current = photos[Math.min(index, photos.length - 1)];
  return (
    <View style={[styles.wrap, style]}>
      <Photo
        accessibilityLabel={`Photo ${index + 1} sur ${photos.length} de ${name}`}
        style={StyleSheet.absoluteFill}
        uri={current?.url}
      />
      {children}
      {photos.length > 1 ? (
        <>
          <View pointerEvents="none" style={styles.bars}>
            {photos.map((p, i) => (
              <View key={p.id} style={[styles.bar, { backgroundColor: i === index ? "#FFFFFF" : "rgba(255,255,255,0.4)" }]} />
            ))}
          </View>
          <Pressable
            accessibilityLabel="Photo précédente"
            onPress={() => setIndex((i) => Math.max(0, i - 1))}
            style={[styles.zone, styles.left]}
          />
          <Pressable
            accessibilityLabel="Photo suivante"
            onPress={() => setIndex((i) => Math.min(photos.length - 1, i + 1))}
            style={[styles.zone, styles.right]}
          />
        </>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { overflow: "hidden" },
  bars: { position: "absolute", top: 10, left: 10, right: 10, flexDirection: "row", gap: 4 },
  bar: { flex: 1, height: 3, borderRadius: 2 },
  zone: { position: "absolute", top: 0, bottom: "35%", width: "40%" },
  left: { left: 0 },
  right: { right: 0 }
});
