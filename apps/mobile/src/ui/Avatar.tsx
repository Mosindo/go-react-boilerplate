import { Image } from "expo-image";
import React from "react";
import { View } from "react-native";
import { mediaUrl } from "../api/client";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

type Props = {
  uri?: string | null;
  name: string;
  size?: number;
  ring?: boolean;
};

export function Avatar({ uri, name, size = 52, ring }: Props) {
  const { colors } = useTheme();
  const style = {
    width: size,
    height: size,
    borderRadius: size / 2,
    backgroundColor: colors.surfaceAlt,
    borderWidth: ring ? 2.5 : 0,
    borderColor: colors.primary
  };
  if (!uri) {
    return (
      <View style={[style, { alignItems: "center", justifyContent: "center" }]} accessibilityLabel={name}>
        <Text variant="bodyStrong" tone="muted">
          {name.slice(0, 1).toUpperCase() || "?"}
        </Text>
      </View>
    );
  }
  return (
    <Image
      source={{ uri: mediaUrl(uri) }}
      style={style}
      contentFit="cover"
      transition={150}
      cachePolicy="memory-disk"
      accessibilityLabel={`Photo de ${name}`}
    />
  );
}
