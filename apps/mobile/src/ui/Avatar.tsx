import { Image } from "expo-image";
import React from "react";
import { View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

export function Avatar({ uri, name, size = 52, ring }: { uri: string | null | undefined; name: string; size?: number; ring?: boolean }) {
  const { colors } = useTheme();
  const style = {
    width: size,
    height: size,
    borderRadius: size / 2,
    borderWidth: ring ? 2.5 : 0,
    borderColor: colors.primary
  };
  if (uri) {
    return (
      <Image
        source={{ uri }}
        style={style}
        contentFit="cover"
        transition={150}
        cachePolicy="memory-disk"
        accessibilityLabel={`Photo de ${name}`}
      />
    );
  }
  return (
    <View style={[style, { backgroundColor: colors.primarySoft, alignItems: "center", justifyContent: "center" }]}>
      <Text variant="heading" tone="primary">
        {name.slice(0, 1).toUpperCase() || "?"}
      </Text>
    </View>
  );
}
