import React from "react";
import { StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { Image, type ImageStyle } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { mediaUrl } from "../api/config";
import { useTheme } from "../theme";

export type PhotoProps = {
  uri: string | null | undefined;
  style?: StyleProp<ImageStyle>;
  accessibilityLabel?: string;
};

/** Remote photo with disk caching; signed URLs are stable for an hour. */
export function Photo({ uri, style, accessibilityLabel }: PhotoProps) {
  const { colors } = useTheme();
  const source = mediaUrl(uri);
  if (!source) {
    return (
      <View
        accessibilityLabel={accessibilityLabel}
        style={[styles.placeholder, { backgroundColor: colors.surfaceAlt }, style as StyleProp<ViewStyle>]}
      >
        <Ionicons color={colors.textSubtle} name="person" size={28} />
      </View>
    );
  }
  return (
    <Image
      accessibilityLabel={accessibilityLabel}
      cachePolicy="memory-disk"
      contentFit="cover"
      source={{ uri: source }}
      style={[{ backgroundColor: colors.surfaceAlt }, style]}
      transition={180}
    />
  );
}

export function Avatar({ uri, size = 52, label }: { uri: string | null | undefined; size?: number; label?: string }) {
  return <Photo accessibilityLabel={label} style={{ width: size, height: size, borderRadius: size / 2 }} uri={uri} />;
}

const styles = StyleSheet.create({
  placeholder: { alignItems: "center", justifyContent: "center", overflow: "hidden" }
});
