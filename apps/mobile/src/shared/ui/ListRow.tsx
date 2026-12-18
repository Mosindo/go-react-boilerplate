import React from "react";
import { Pressable, StyleSheet, Switch, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { Text } from "./Text";
import { colors, spacing } from "./tokens";

type IconName = React.ComponentProps<typeof Ionicons>["name"];

type ListRowProps = {
  icon?: IconName;
  label: string;
  description?: string;
  onPress?: () => void;
  danger?: boolean;
  testID?: string;
};

export function ListRow({ icon, label, description, onPress, danger, testID }: ListRowProps) {
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      style={({ pressed }) => [styles.row, pressed ? styles.pressed : null]}
      testID={testID}
    >
      {icon ? <Ionicons color={danger ? colors.danger : colors.textMuted} name={icon} size={22} /> : null}
      <View style={styles.text}>
        <Text tone={danger ? "danger" : "default"}>{label}</Text>
        {description ? (
          <Text tone="subtle" variant="caption">
            {description}
          </Text>
        ) : null}
      </View>
      {onPress ? <Ionicons color={colors.textSubtle} name="chevron-forward" size={18} /> : null}
    </Pressable>
  );
}

type SwitchRowProps = {
  label: string;
  description?: string;
  value: boolean;
  onValueChange: (value: boolean) => void;
  disabled?: boolean;
  testID?: string;
};

export function SwitchRow({ label, description, value, onValueChange, disabled, testID }: SwitchRowProps) {
  return (
    <View style={styles.row}>
      <View style={styles.text}>
        <Text>{label}</Text>
        {description ? (
          <Text tone="subtle" variant="caption">
            {description}
          </Text>
        ) : null}
      </View>
      <Switch
        accessibilityLabel={label}
        disabled={disabled}
        onValueChange={onValueChange}
        testID={testID}
        thumbColor={value ? colors.white : colors.textMuted}
        trackColor={{ false: colors.surfaceSubtle, true: colors.primary }}
        value={value}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md,
    paddingVertical: spacing.md,
    minHeight: 56
  },
  pressed: {
    opacity: 0.7
  },
  text: {
    flex: 1,
    gap: 2
  }
});
