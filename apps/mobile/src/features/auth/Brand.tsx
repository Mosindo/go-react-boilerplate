import React from "react";
import { StyleSheet, View } from "react-native";
import { useTheme } from "../../theme";
import { Text } from "../../ui";

export function Brand({ size = "large" }: { size?: "large" | "small" }) {
  const { colors } = useTheme();
  const large = size === "large";
  return (
    <View accessibilityLabel="Lueur" accessibilityRole="header" style={styles.row}>
      <View
        style={[
          styles.glow,
          { backgroundColor: colors.primary, width: large ? 14 : 9, height: large ? 14 : 9, shadowColor: colors.primary }
        ]}
      />
      <Text style={{ fontSize: large ? 44 : 26, lineHeight: large ? 52 : 32, letterSpacing: -0.5 }} variant="display">
        lueur
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: 10
  },
  glow: {
    borderRadius: 999,
    shadowOpacity: 0.8,
    shadowRadius: 10,
    shadowOffset: { width: 0, height: 0 }
  }
});
