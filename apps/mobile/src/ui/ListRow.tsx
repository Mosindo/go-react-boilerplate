import React from "react";
import { Pressable, StyleSheet, Switch, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { spacing, useTheme } from "../theme";
import { Text } from "./Text";

type Props = {
  icon?: React.ComponentProps<typeof Ionicons>["name"];
  label: string;
  detail?: string;
  onPress?: () => void;
  danger?: boolean;
  toggle?: { value: boolean; onChange: (value: boolean) => void; disabled?: boolean };
  last?: boolean;
  testID?: string;
};

export function ListRow({ icon, label, detail, onPress, danger, toggle, last, testID }: Props) {
  const { colors } = useTheme();
  const color = danger ? colors.danger : colors.text;
  const content = (
    <View style={[styles.row, !last ? { borderBottomWidth: StyleSheet.hairlineWidth, borderBottomColor: colors.border } : null]}>
      {icon ? <Ionicons name={icon} size={20} color={danger ? colors.danger : colors.textMuted} /> : null}
      <View style={styles.texts}>
        <Text style={{ color }}>{label}</Text>
        {detail ? (
          <Text variant="caption" tone="muted">
            {detail}
          </Text>
        ) : null}
      </View>
      {toggle ? (
        <Switch
          accessibilityLabel={label}
          value={toggle.value}
          onValueChange={toggle.onChange}
          disabled={toggle.disabled}
          trackColor={{ true: colors.primary, false: colors.surfaceRaised }}
          thumbColor="#FFFFFF"
          {...({ activeThumbColor: "#FFFFFF" } as object)}
        />
      ) : onPress ? (
        <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} />
      ) : null}
    </View>
  );
  if (!onPress) {
    return content;
  }
  return (
    <Pressable
      testID={testID}
      accessibilityRole="button"
      accessibilityLabel={label}
      onPress={onPress}
      style={({ pressed }) => (pressed ? { backgroundColor: colors.surfaceAlt } : null)}
    >
      {content}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: spacing.sm, paddingHorizontal: spacing.md, paddingVertical: 14 },
  texts: { flex: 1, gap: 2 }
});
