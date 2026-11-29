import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { Text } from "./Text";

/** Brand mark: two overlapping circles, two people meeting halfway. */
export function LogoMark({ size = 56 }: { size?: number }) {
  const { colors } = useTheme();
  const circle = size * 0.62;
  return (
    <View style={{ width: size, height: circle }} accessibilityLabel="Hearth" accessibilityRole="image">
      <View style={[styles.circle, { width: circle, height: circle, borderRadius: circle / 2, backgroundColor: colors.accent, left: 0 }]} />
      <View
        style={[
          styles.circle,
          { width: circle, height: circle, borderRadius: circle / 2, backgroundColor: colors.gold, right: 0, opacity: 0.85 }
        ]}
      />
    </View>
  );
}

export function Wordmark() {
  return (
    <View style={styles.wordmark}>
      <LogoMark size={44} />
      <Text variant="title">hearth</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  circle: { position: "absolute", top: 0 },
  wordmark: { flexDirection: "row", alignItems: "center", gap: 10 }
});
