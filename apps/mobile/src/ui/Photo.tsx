import React from "react";
import { View, type StyleProp, type ViewStyle } from "react-native";
import { Image, type ImageStyle } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { resolveUrl } from "../api/client";
import type { Photo as PhotoType } from "../api/types";
import { useTheme } from "../theme";

type Props = {
  photo: PhotoType | null | undefined;
  style?: StyleProp<ImageStyle>;
  accessibilityLabel?: string;
  priority?: "low" | "normal" | "high";
};

/**
 * Signed photo URLs rotate every ~30 minutes; caching by photo id avoids
 * re-downloading the same image when only the signature changed.
 */
export function ProfilePhoto({ photo, style, accessibilityLabel, priority = "normal" }: Props) {
  const { colors } = useTheme();
  if (!photo) {
    return (
      <View style={[{ backgroundColor: colors.surfaceMuted, alignItems: "center", justifyContent: "center" }, style as StyleProp<ViewStyle>]}>
        <Ionicons color={colors.textSubtle} name="person" size={32} />
      </View>
    );
  }
  return (
    <Image
      accessibilityLabel={accessibilityLabel}
      cachePolicy="memory-disk"
      contentFit="cover"
      priority={priority}
      recyclingKey={photo.id}
      source={{ uri: resolveUrl(photo.url), cacheKey: photo.id }}
      style={[{ backgroundColor: colors.surfaceMuted }, style]}
      transition={180}
    />
  );
}

export function Avatar({ photo, size = 48, label }: { photo: PhotoType | null | undefined; size?: number; label?: string }) {
  return <ProfilePhoto accessibilityLabel={label} photo={photo} style={{ width: size, height: size, borderRadius: size / 2 }} />;
}
