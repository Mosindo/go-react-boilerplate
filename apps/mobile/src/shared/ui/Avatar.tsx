import React, { useMemo } from "react";
import { Image } from "expo-image";
import { StyleSheet, View, type StyleProp, type TextStyle, type ViewStyle } from "react-native";
import { Text } from "./Text";
import { colors, controls } from "./tokens";

export type AvatarProps = {
  name?: string;
  size?: number;
  style?: StyleProp<ViewStyle>;
  textStyle?: StyleProp<TextStyle>;
  uri?: string | null;
};

function getInitials(name?: string): string {
  if (!name) {
    return "?";
  }

  const parts = name
    .trim()
    .split(/\s+/)
    .filter(Boolean);

  if (parts.length === 0) {
    return "?";
  }

  if (parts.length === 1) {
    return parts[0].slice(0, 2).toUpperCase();
  }

  return `${parts[0][0] ?? ""}${parts[1][0] ?? ""}`.toUpperCase();
}

const styles = StyleSheet.create({
  container: {
    alignItems: "center",
    justifyContent: "center",
    backgroundColor: colors.primarySoft,
    borderWidth: 1,
    borderColor: colors.primaryBorder,
    overflow: "hidden"
  },
  image: {
    width: "100%",
    height: "100%"
  }
});

export function Avatar({ name, size = controls.avatar.md, style, textStyle, uri }: AvatarProps) {
  const initials = useMemo(() => getInitials(name), [name]);

  return (
    <View
      style={[
        styles.container,
        {
          width: size,
          height: size,
          borderRadius: size / 2
        },
        style
      ]}
    >
      {uri ? (
        <Image accessibilityIgnoresInvertColors cachePolicy="memory-disk" contentFit="cover" recyclingKey={uri} source={{ uri }} style={styles.image} transition={150} />
      ) : (
        <Text
          style={textStyle}
          tone="primary"
          variant={size >= controls.avatar.lg ? "heading" : "label"}
          weight="bold"
        >
          {initials}
        </Text>
      )}
    </View>
  );
}
