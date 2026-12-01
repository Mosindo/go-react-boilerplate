import React from "react";
import { StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { Image } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { apiUrl } from "../api/client";
import { useTheme } from "../theme/ThemeProvider";

type PhotoProps = {
  url?: string;
  style?: StyleProp<ViewStyle>;
  accessibilityLabel?: string;
  priority?: "low" | "normal" | "high";
};

/**
 * Displays a signed photo URL with memory+disk caching. Signed URLs are
 * stable for about an hour, so the cache key is the URL without its
 * signature to survive re-signing.
 */
export function Photo({ url, style, accessibilityLabel, priority = "normal" }: PhotoProps) {
  const theme = useTheme();
  if (!url) {
    return (
      <View style={[styles.placeholder, { backgroundColor: theme.colors.surfaceAlt }, style]}>
        <Ionicons color={theme.colors.textSubtle} name="person" size={28} />
      </View>
    );
  }
  const cacheKey = url.split("?")[0];
  return (
    <Image
      accessibilityLabel={accessibilityLabel}
      cachePolicy="memory-disk"
      contentFit="cover"
      priority={priority}
      recyclingKey={cacheKey}
      source={{ uri: apiUrl(url), cacheKey }}
      style={[{ backgroundColor: theme.colors.surfaceAlt }, style as object]}
      transition={180}
    />
  );
}

export function Avatar({ url, size = 52, label }: { url?: string; size?: number; label?: string }) {
  return <Photo accessibilityLabel={label} style={{ width: size, height: size, borderRadius: size / 2 }} url={url} />;
}

const styles = StyleSheet.create({
  placeholder: { alignItems: "center", justifyContent: "center" }
});
