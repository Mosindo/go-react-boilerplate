import React from "react";
import { View } from "react-native";
import { Image } from "expo-image";
import { useTheme } from "../theme";
import { Text } from "./Text";

type Props = { uri: string | null | undefined; name: string; size?: number; ring?: boolean };

export function Avatar({ uri, name, size = 52, ring = false }: Props) {
  const theme = useTheme();
  const style = {
    width: size,
    height: size,
    borderRadius: size / 2,
    borderWidth: ring ? 2.5 : 0,
    borderColor: theme.colors.accent,
    backgroundColor: theme.colors.accentSoft,
    overflow: "hidden" as const,
    alignItems: "center" as const,
    justifyContent: "center" as const
  };
  if (!uri) {
    return (
      <View accessibilityLabel={name} style={style}>
        <Text color="accent" style={{ fontSize: size * 0.4, lineHeight: size * 0.5 }} variant="bodyStrong">
          {name.slice(0, 1).toUpperCase()}
        </Text>
      </View>
    );
  }
  return (
    <View style={style}>
      <Image
        accessibilityLabel={`Photo de ${name}`}
        cachePolicy="memory-disk"
        contentFit="cover"
        recyclingKey={uri}
        source={{ uri }}
        style={{ width: size, height: size }}
        transition={150}
      />
    </View>
  );
}
