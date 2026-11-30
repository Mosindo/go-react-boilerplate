import React from "react";
import { StyleSheet, View, type StyleProp, type ViewStyle } from "react-native";
import { Image, type ImageStyle } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { mediaUrl } from "../api/client";
import type { Photo as PhotoModel } from "../api/types";
import { useTheme } from "../theme";

type PhotoProps = {
  photo?: PhotoModel | null;
  variant?: "full" | "thumb";
  style?: StyleProp<ImageStyle>;
  accessibilityLabel?: string;
  priority?: "low" | "normal" | "high";
};

/**
 * Displays a member photo. Signed URLs rotate every hour, so the cache key is
 * derived from the photo id to keep images cached across URL rotations.
 */
export function Photo({ photo, variant = "full", style, accessibilityLabel, priority }: PhotoProps) {
  const { colors } = useTheme();
  if (!photo) {
    return (
      <View style={[styles.placeholder, { backgroundColor: colors.surfaceMuted }, style as StyleProp<ViewStyle>]}>
        <Ionicons color={colors.textSubtle} name="person" size={32} />
      </View>
    );
  }
  const url = variant === "thumb" ? photo.thumbUrl : photo.url;
  return (
    <Image
      accessibilityLabel={accessibilityLabel}
      cachePolicy="memory-disk"
      contentFit="cover"
      priority={priority}
      recyclingKey={`${photo.id}-${variant}`}
      source={{ uri: mediaUrl(url), cacheKey: `${photo.id}-${variant}` }}
      style={[{ backgroundColor: colors.surfaceMuted }, style]}
      transition={150}
    />
  );
}

export function Avatar({ photo, size = 52, label }: { photo?: PhotoModel | null; size?: number; label?: string }) {
  return <Photo accessibilityLabel={label} photo={photo} style={{ width: size, height: size, borderRadius: size / 2 }} variant="thumb" />;
}

const styles = StyleSheet.create({
  placeholder: {
    alignItems: "center",
    justifyContent: "center"
  }
});
