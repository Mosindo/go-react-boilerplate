import React, { useState } from "react";
import { Pressable, View, type StyleProp, type ViewStyle } from "react-native";
import type { Photo } from "../api/types";
import { useTheme } from "../theme/ThemeProvider";
import { RemoteImage } from "../ui";

type Props = {
  photos: Photo[];
  name: string;
  style?: StyleProp<ViewStyle>;
  children?: React.ReactNode;
};

/** Tap the left/right half to browse photos; bars show the position. */
export function PhotoCarousel({ photos, name, style, children }: Props) {
  const t = useTheme();
  const [index, setIndex] = useState(0);
  const current = photos[Math.min(index, Math.max(0, photos.length - 1))];
  return (
    <View style={[{ overflow: "hidden", backgroundColor: t.colors.surfaceMuted }, style]}>
      <RemoteImage
        path={current?.url}
        priority="high"
        accessibilityLabel={`Photo ${index + 1} of ${photos.length} of ${name}`}
        style={{ position: "absolute", width: "100%", height: "100%" }}
      />
      {photos.length > 1 ? (
        <>
          <View style={{ position: "absolute", top: 10, left: 10, right: 10, flexDirection: "row", gap: 4 }}>
            {photos.map((p, i) => (
              <View
                key={p.id}
                style={{ flex: 1, height: 3, borderRadius: 2, backgroundColor: i === index ? "#FFFFFF" : "rgba(255,255,255,0.4)" }}
              />
            ))}
          </View>
          <View style={{ position: "absolute", top: 0, bottom: "35%", left: 0, right: 0, flexDirection: "row" }}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Previous photo"
              style={{ flex: 1 }}
              onPress={() => setIndex((i) => Math.max(0, i - 1))}
            />
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Next photo"
              style={{ flex: 1 }}
              onPress={() => setIndex((i) => Math.min(photos.length - 1, i + 1))}
            />
          </View>
        </>
      ) : null}
      {children}
    </View>
  );
}
