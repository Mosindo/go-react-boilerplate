import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { useTheme } from "../../theme";
import { Text } from "./Text";

export type MenuItemProps = {
  label: string;
  description?: string;
  onPress: () => void;
  destructive?: boolean;
  trailing?: string;
  testID?: string;
};

export function MenuItem({ label, description, onPress, destructive = false, trailing = "›", testID }: MenuItemProps) {
  const { colors, spacing } = useTheme();
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [
        styles.row,
        { paddingVertical: spacing.md, borderBottomColor: colors.border },
        pressed ? { opacity: 0.6 } : null
      ]}
    >
      <View style={styles.text}>
        <Text variant="label" tone={destructive ? "danger" : "default"}>
          {label}
        </Text>
        {description ? (
          <Text variant="caption" tone="muted" style={{ marginTop: 2 }}>
            {description}
          </Text>
        ) : null}
      </View>
      <Text tone="subtle">{trailing}</Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", borderBottomWidth: StyleSheet.hairlineWidth },
  text: { flex: 1 }
});
