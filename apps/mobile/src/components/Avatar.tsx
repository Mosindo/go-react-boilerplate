import React from "react";
import { Image, StyleSheet, View } from "react-native";
import { mediaUrl } from "../api/client";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

type Props = {
  name: string;
  photoUrl?: string | null;
  size?: number;
};

export function Avatar({ name, photoUrl, size = 52 }: Props) {
  const { colors } = useTheme();
  const uri = mediaUrl(photoUrl);
  const box = { width: size, height: size, borderRadius: size / 2 };
  if (uri) {
    return (
      <Image source={{ uri }} style={[box, { backgroundColor: colors.surfaceMuted }]} accessibilityLabel={`Photo de ${name}`} />
    );
  }
  return (
    <View style={[box, styles.fallback, { backgroundColor: colors.accentSoft }]}>
      <Text variant="heading" style={{ color: colors.accent }}>
        {name.slice(0, 1).toUpperCase()}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  fallback: { alignItems: "center", justifyContent: "center" }
});
