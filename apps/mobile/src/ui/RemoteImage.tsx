import React from "react";
import { StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { Image, type ImageStyle } from "expo-image";
import { absoluteUrl } from "../api/config";
import { useTheme } from "../theme/ThemeProvider";
import { initials } from "../lib/format";
import { AppText } from "./Text";

type RemoteImageProps = {
  url: string | null | undefined;
  style?: StyleProp<ImageStyle>;
  accessibilityLabel?: string;
  priority?: "low" | "normal" | "high";
};

/** Cached image from the API (signed media URLs are stable for hours). */
export function RemoteImage({ url, style, accessibilityLabel, priority }: RemoteImageProps) {
  const t = useTheme();
  if (!url) {
    return <View style={[{ backgroundColor: t.colors.surfaceAlt }, style as StyleProp<ViewStyle>]} />;
  }
  return (
    <Image
      accessibilityLabel={accessibilityLabel}
      cachePolicy="memory-disk"
      contentFit="cover"
      priority={priority}
      recyclingKey={url}
      source={{ uri: absoluteUrl(url) }}
      style={[{ backgroundColor: t.colors.surfaceAlt }, style]}
      transition={150}
    />
  );
}

export function Avatar({ url, name, size = 52 }: { url: string | null | undefined; name: string; size?: number }) {
  const t = useTheme();
  if (url) {
    return (
      <RemoteImage
        accessibilityLabel={`Photo de ${name}`}
        style={{ width: size, height: size, borderRadius: size / 2 }}
        url={url}
      />
    );
  }
  return (
    <View
      style={[
        styles.fallback,
        { width: size, height: size, borderRadius: size / 2, backgroundColor: t.colors.primarySoft }
      ]}
    >
      <AppText style={{ color: t.colors.primary, fontWeight: "800" }} variant="heading">
        {initials(name)}
      </AppText>
    </View>
  );
}

const styles = StyleSheet.create({
  fallback: { alignItems: "center", justifyContent: "center" }
});
