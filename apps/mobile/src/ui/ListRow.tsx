import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { useTheme } from "../theme";
import { Text } from "./Text";

type ListRowProps = {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  value?: string;
  onPress?: () => void;
  destructive?: boolean;
  right?: React.ReactNode;
  testID?: string;
};

export function ListRow({ icon, label, value, onPress, destructive, right, testID }: ListRowProps) {
  const { colors, spacing } = useTheme();
  const color = destructive ? colors.danger : colors.text;
  return (
    <Pressable
      accessibilityRole={onPress ? "button" : undefined}
      accessibilityLabel={label}
      onPress={onPress}
      disabled={!onPress}
      testID={testID}
      style={({ pressed }) => [
        styles.row,
        { paddingVertical: spacing.sm + 2, backgroundColor: pressed ? colors.surfaceAlt : "transparent" }
      ]}
    >
      <View style={[styles.icon, { backgroundColor: destructive ? colors.dangerSoft : colors.surfaceAlt }]}>
        <Ionicons name={icon} size={18} color={color} />
      </View>
      <Text style={[styles.label, { color }]} weight="medium">
        {label}
      </Text>
      {value ? (
        <Text tone="muted" variant="label" numberOfLines={1} style={styles.value}>
          {value}
        </Text>
      ) : null}
      {right ?? (onPress ? <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} /> : null)}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: 14, paddingHorizontal: 4, borderRadius: 12 },
  icon: { width: 36, height: 36, borderRadius: 12, alignItems: "center", justifyContent: "center" },
  label: { flex: 1 },
  value: { maxWidth: "45%" }
});
