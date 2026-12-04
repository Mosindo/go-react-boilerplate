import React from "react";
import { type StyleProp, type ImageStyle } from "react-native";
import { Image } from "expo-image";
import { apiUrl } from "../api/client";
import { useTheme } from "../theme";

type RemoteImageProps = {
  uri: string | null | undefined;
  style: StyleProp<ImageStyle>;
  accessibilityLabel?: string;
  priority?: "low" | "normal" | "high";
};

/** Cached image loaded from a signed API URL. */
export function RemoteImage({ uri, style, accessibilityLabel, priority = "normal" }: RemoteImageProps) {
  const { colors } = useTheme();
  return (
    <Image
      source={uri ? { uri: apiUrl(uri) } : null}
      style={[{ backgroundColor: colors.surfaceMuted }, style]}
      contentFit="cover"
      transition={180}
      cachePolicy="memory-disk"
      priority={priority}
      accessibilityLabel={accessibilityLabel}
      accessible={!!accessibilityLabel}
    />
  );
}
