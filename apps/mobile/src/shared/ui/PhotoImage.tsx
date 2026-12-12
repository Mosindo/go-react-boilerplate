import React, { useState } from "react";
import { Image, StyleSheet, View, type ImageStyle, type StyleProp } from "react-native";
import { resolveApiUrl } from "../../api/client";
import type { Photo } from "../../api/types";
import { useTheme } from "../../theme";
import { Text } from "./Text";

export type PhotoImageProps = {
  photo: Photo | null | undefined;
  fallbackLabel?: string;
  style?: StyleProp<ImageStyle>;
  accessibilityLabel?: string;
};

/** Renders a signed profile photo, with a soft monogram fallback while missing or failing. */
export function PhotoImage({ photo, fallbackLabel = "", style, accessibilityLabel }: PhotoImageProps) {
  const { colors } = useTheme();
  const [failedUrl, setFailedUrl] = useState<string | null>(null);
  const uri = photo ? resolveApiUrl(photo.url) : null;

  if (!uri || failedUrl === uri) {
    return (
      <View
        style={[styles.fallback, { backgroundColor: colors.accentSoft }, style as StyleProp<ImageStyle>]}
        accessibilityLabel={accessibilityLabel}
      >
        <Text variant="title" tone="accent">
          {fallbackLabel.slice(0, 1).toUpperCase()}
        </Text>
      </View>
    );
  }

  return (
    <Image
      source={{ uri }}
      style={[{ backgroundColor: colors.surfaceMuted }, style]}
      resizeMode="cover"
      accessibilityLabel={accessibilityLabel}
      onError={() => setFailedUrl(uri)}
    />
  );
}

const styles = StyleSheet.create({
  fallback: { alignItems: "center", justifyContent: "center", overflow: "hidden" }
});
