import React, { useState } from "react";
import { Image, StyleSheet, View, type ImageStyle, type StyleProp } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { resolveMediaUrl } from "../api/client";
import { useTheme } from "../theme";

type Props = {
  url?: string | null;
  style?: StyleProp<ImageStyle>;
  accessibilityLabel?: string;
};

/** Profile photo loaded from a signed media URL, with a graceful placeholder. */
export function Photo({ url, style, accessibilityLabel }: Props) {
  const { colors } = useTheme();
  const [failed, setFailed] = useState(false);
  if (!url || failed) {
    return (
      <View style={[styles.placeholder, { backgroundColor: colors.surfaceAlt }, style as object]}>
        <Ionicons name="person" size={32} color={colors.textSubtle} />
      </View>
    );
  }
  return (
    <Image
      accessibilityLabel={accessibilityLabel}
      source={{ uri: resolveMediaUrl(url) }}
      style={[{ backgroundColor: colors.surfaceAlt }, style]}
      resizeMode="cover"
      onError={() => setFailed(true)}
    />
  );
}

export function Avatar({ url, size = 48, label }: { url?: string | null; size?: number; label?: string }) {
  return <Photo url={url} accessibilityLabel={label} style={{ width: size, height: size, borderRadius: size / 2 }} />;
}

const styles = StyleSheet.create({
  placeholder: { alignItems: "center", justifyContent: "center" }
});
