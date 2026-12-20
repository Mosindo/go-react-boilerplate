import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { Text } from "../ui";

/** Two overlapping circles: two people meeting halfway. */
export function BrandMark({ size = 56 }: { size?: number }) {
  const theme = useTheme();
  const circle = { width: size, height: size, borderRadius: size / 2 };
  return (
    <View accessibilityLabel="Meetsme" accessibilityRole="image" style={[styles.row, { height: size }]}>
      <View style={[circle, { backgroundColor: theme.colors.accent }]} />
      <View
        style={[
          circle,
          styles.second,
          { marginLeft: -size * 0.38, borderColor: theme.colors.accent, backgroundColor: theme.colors.accentSoft }
        ]}
      />
    </View>
  );
}

export function Wordmark() {
  return (
    <View style={styles.wordmark}>
      <BrandMark size={28} />
      <Text variant="title">meetsme</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center" },
  second: { borderWidth: 3, opacity: 0.95 },
  wordmark: { flexDirection: "row", alignItems: "center", gap: 10 }
});
