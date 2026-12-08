import React from "react";
import { View, type StyleProp, type ViewStyle } from "react-native";
import { Image, type ImageStyle } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { mediaUrl } from "../api/client";
import { useTheme } from "../theme/ThemeProvider";

type RemoteImageProps = {
  path: string | null | undefined;
  style?: StyleProp<ImageStyle>;
  accessibilityLabel?: string;
  priority?: "low" | "normal" | "high";
};

/** Cached image backed by expo-image (memory + disk cache, fade-in). */
export function RemoteImage({ path, style, accessibilityLabel, priority = "normal" }: RemoteImageProps) {
  const t = useTheme();
  const uri = mediaUrl(path);
  if (!uri) {
    return (
      <View
        style={[{ backgroundColor: t.colors.surfaceMuted, alignItems: "center", justifyContent: "center" }, style as StyleProp<ViewStyle>]}
        accessibilityLabel={accessibilityLabel}
      >
        <Ionicons name="person" size={28} color={t.colors.textSubtle} />
      </View>
    );
  }
  return (
    <Image
      source={{ uri }}
      style={[{ backgroundColor: t.colors.surfaceMuted }, style]}
      contentFit="cover"
      transition={180}
      cachePolicy="memory-disk"
      priority={priority}
      accessibilityLabel={accessibilityLabel}
    />
  );
}

export function Avatar({ path, size = 48, label }: { path: string | null | undefined; size?: number; label?: string }) {
  return <RemoteImage path={path} accessibilityLabel={label} style={{ width: size, height: size, borderRadius: size / 2 }} />;
}
