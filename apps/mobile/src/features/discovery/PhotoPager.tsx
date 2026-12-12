import React, { useState } from "react";
import { Pressable, StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import type { Photo } from "../../api/types";
import { useTheme } from "../../theme";
import { PhotoImage } from "../../shared/ui";

type PhotoPagerProps = {
  photos: Photo[];
  name: string;
  style?: StyleProp<ViewStyle>;
  radius?: number;
};

/** Tap the left or right half to move between photos; bars show the position. */
export function PhotoPager({ photos, name, style, radius = 0 }: PhotoPagerProps) {
  const { colors } = useTheme();
  const [index, setIndex] = useState(0);
  const safeIndex = Math.min(index, Math.max(0, photos.length - 1));
  const photo = photos[safeIndex] ?? null;

  return (
    <View style={[styles.wrap, { borderRadius: radius }, style]}>
      <PhotoImage
        photo={photo}
        fallbackLabel={name}
        accessibilityLabel={`${name}, photo ${safeIndex + 1} of ${Math.max(photos.length, 1)}`}
        style={[StyleSheet.absoluteFillObject, { borderRadius: radius }]}
      />
      {photos.length > 1 ? (
        <>
          <View style={styles.bars} pointerEvents="none">
            {photos.map((item, itemIndex) => (
              <View
                key={item.id}
                style={[styles.bar, { backgroundColor: itemIndex === safeIndex ? colors.onAccent : "rgba(255,255,255,0.45)" }]}
              />
            ))}
          </View>
          <View style={styles.tapZones}>
            <Pressable
              style={styles.flex}
              accessibilityRole="button"
              accessibilityLabel="Previous photo"
              onPress={() => setIndex(Math.max(0, safeIndex - 1))}
            />
            <Pressable
              style={styles.flex}
              accessibilityRole="button"
              accessibilityLabel="Next photo"
              onPress={() => setIndex(Math.min(photos.length - 1, safeIndex + 1))}
            />
          </View>
        </>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { overflow: "hidden" },
  bars: { position: "absolute", top: 10, left: 12, right: 12, flexDirection: "row", gap: 4, zIndex: 2 },
  bar: { flex: 1, height: 3, borderRadius: 2 },
  tapZones: { ...StyleSheet.absoluteFillObject, flexDirection: "row" },
  flex: { flex: 1 }
});
