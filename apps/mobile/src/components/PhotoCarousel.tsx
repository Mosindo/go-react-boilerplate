import React, { useState } from "react";
import { Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { Image } from "expo-image";
import type { Photo } from "../api/types";
import { useTheme } from "../theme";
import { Text } from "../ui";

type Props = {
  photos: Photo[];
  name: string;
  style?: StyleProp<ViewStyle>;
  children?: React.ReactNode;
};

/** Tap the left/right half of the picture to browse photos. */
export function PhotoCarousel({ photos, name, style, children }: Props) {
  const theme = useTheme();
  const [index, setIndex] = useState(0);
  const safeIndex = Math.min(index, Math.max(0, photos.length - 1));
  const photo = photos[safeIndex];

  return (
    <View style={[styles.wrap, { backgroundColor: theme.colors.surfaceMuted }, style]}>
      {photo ? (
        <Image
          accessibilityLabel={`Photo ${safeIndex + 1} sur ${photos.length} de ${name}`}
          cachePolicy="memory-disk"
          contentFit="cover"
          recyclingKey={photo.id}
          source={{ uri: photo.url }}
          style={StyleSheet.absoluteFill}
          transition={120}
        />
      ) : (
        <View style={styles.placeholder}>
          <Text color="textMuted">Pas de photo</Text>
        </View>
      )}
      {photos.length > 1 ? (
        <>
          <View style={styles.indicators} pointerEvents="none">
            {photos.map((item, itemIndex) => (
              <View
                key={item.id}
                style={[styles.indicator, { backgroundColor: itemIndex === safeIndex ? "#FFFFFF" : "rgba(255,255,255,0.4)" }]}
              />
            ))}
          </View>
          <View style={styles.tapZones}>
            <Pressable
              accessibilityLabel="Photo précédente"
              accessibilityRole="button"
              onPress={() => setIndex(Math.max(0, safeIndex - 1))}
              style={styles.flex}
            />
            <Pressable
              accessibilityLabel="Photo suivante"
              accessibilityRole="button"
              onPress={() => setIndex(Math.min(photos.length - 1, safeIndex + 1))}
              style={styles.flex}
            />
          </View>
        </>
      ) : null}
      {children}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { overflow: "hidden" },
  placeholder: { flex: 1, alignItems: "center", justifyContent: "center" },
  indicators: { position: "absolute", top: 10, left: 12, right: 12, flexDirection: "row", gap: 4, zIndex: 2 },
  indicator: { flex: 1, height: 3, borderRadius: 2 },
  tapZones: { ...StyleSheet.absoluteFillObject, flexDirection: "row", zIndex: 1 },
  flex: { flex: 1 }
});
