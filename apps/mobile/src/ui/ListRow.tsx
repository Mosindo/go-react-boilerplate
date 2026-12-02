import { Ionicons } from "@expo/vector-icons";
import React, { type ReactNode } from "react";
import { Platform, Pressable, StyleSheet, Switch, View, type SwitchProps } from "react-native";
import { spacing, useTheme } from "../theme";
import type { IconName } from "./IconButton";
import { Text } from "./Text";

// react-native-web paints the active thumb with its own default color unless told otherwise.
const webSwitchProps: Partial<SwitchProps> = Platform.OS === "web" ? ({ activeThumbColor: "#FFFFFF" } as Partial<SwitchProps>) : {};

type ListRowProps = {
  icon?: IconName;
  title: string;
  subtitle?: string;
  onPress?: () => void;
  danger?: boolean;
  right?: ReactNode;
  switchValue?: boolean;
  onSwitch?: (value: boolean) => void;
  testID?: string;
};

export function ListRow({ icon, title, subtitle, onPress, danger, right, switchValue, onSwitch, testID }: ListRowProps) {
  const { colors } = useTheme();
  const tint = danger ? colors.danger : colors.text;
  const hasSwitch = typeof switchValue === "boolean" && onSwitch;
  const content = (
    <>
      {icon ? <Ionicons name={icon} size={22} color={tint} /> : null}
      <View style={styles.copy}>
        <Text weight="500" style={{ color: tint }}>
          {title}
        </Text>
        {subtitle ? (
          <Text variant="caption" tone="muted">
            {subtitle}
          </Text>
        ) : null}
      </View>
      {hasSwitch ? (
        <Switch
          value={switchValue}
          onValueChange={onSwitch}
          trackColor={{ true: colors.primary, false: colors.borderStrong }}
          thumbColor="#FFFFFF"
          {...webSwitchProps}
          accessibilityLabel={title}
        />
      ) : (
        (right ?? (onPress ? <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} /> : null))
      )}
    </>
  );

  // A row without its own action stays a plain container so that controls passed in
  // `right` (e.g. a button) remain interactive.
  if (!onPress && !hasSwitch) {
    return (
      <View style={styles.row} testID={testID}>
        {content}
      </View>
    );
  }

  return (
    <Pressable
      accessibilityRole={hasSwitch ? "switch" : "button"}
      accessibilityState={hasSwitch ? { checked: switchValue } : undefined}
      accessibilityLabel={title}
      onPress={hasSwitch ? () => onSwitch(!switchValue) : onPress}
      testID={testID}
      style={({ pressed }) => [styles.row, pressed ? { backgroundColor: colors.surfaceAlt } : null]}
    >
      {content}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: "row", alignItems: "center", gap: spacing.sm, paddingVertical: spacing.sm + 2, paddingHorizontal: spacing.xs, borderRadius: 12 },
  copy: { flex: 1, gap: 2 }
});
