import React from "react";
import { StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { absoluteUrl } from "../config";
import { useTheme } from "../theme";
import { Text } from "./Text";

type AvatarProps = {
  uri?: string | null;
  name: string;
  size?: number;
  cacheKey?: string;
};

export function Avatar({ uri, name, size = 52, cacheKey }: AvatarProps) {
  const { colors } = useTheme();
  const style = { width: size, height: size, borderRadius: size / 2 };
  if (uri) {
    return (
      <Image
        source={{ uri: absoluteUrl(uri), cacheKey }}
        style={[style, { backgroundColor: colors.surfaceMuted }]}
        contentFit="cover"
        transition={150}
        accessibilityLabel={`Photo de ${name}`}
      />
    );
  }
  return (
    <View style={[style, styles.fallback, { backgroundColor: colors.primarySoft }]}>
      <Text variant="heading" tone="primary">
        {name.slice(0, 1).toUpperCase() || "?"}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  fallback: { alignItems: "center", justifyContent: "center" }
});
