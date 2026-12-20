import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme, type ThemeColors } from "../theme";
import { Text } from "./Text";

type Props = {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  value?: string;
  onPress?: () => void;
  tone?: keyof ThemeColors;
  right?: React.ReactNode;
  testID?: string;
};

export function ListRow({ icon, label, value, onPress, tone = "text", right, testID }: Props) {
  const theme = useTheme();
  return (
    <Pressable
      accessibilityLabel={value ? `${label}, ${value}` : label}
      accessibilityRole={onPress ? "button" : undefined}
      disabled={!onPress}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [
        styles.row,
        { backgroundColor: pressed ? theme.colors.surfaceMuted : "transparent", borderRadius: theme.radii.md }
      ]}
    >
      <Ionicons color={theme.colors[tone]} name={icon} size={21} />
      <View style={styles.body}>
        <Text color={tone} variant="bodyStrong">
          {label}
        </Text>
        {value ? (
          <Text color="textMuted" variant="caption">
            {value}
          </Text>
        ) : null}
      </View>
      {right ?? (onPress ? <Ionicons color={theme.colors.textSubtle} name="chevron-forward" size={18} /> : null)}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: 14, paddingVertical: 12, paddingHorizontal: 8, minHeight: 52 },
  body: { flex: 1, gap: 2 }
});
