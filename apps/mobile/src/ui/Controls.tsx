import React from "react";
import { Pressable, StyleSheet, Switch, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { radii, spacing, useTheme } from "../theme";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

export function Stepper({
  label,
  value,
  min,
  max,
  step = 1,
  suffix = "",
  onChange,
  testID
}: {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  suffix?: string;
  onChange: (next: number) => void;
  testID?: string;
}) {
  const { colors } = useTheme();
  return (
    <View style={[styles.row, { borderColor: colors.border, backgroundColor: colors.surface }]} testID={testID}>
      <Text style={styles.flex} variant="label">
        {label}
      </Text>
      <IconButton
        background={colors.surfaceAlt}
        disabled={value <= min}
        icon="remove"
        label={`Diminuer ${label}`}
        onPress={() => onChange(Math.max(min, value - step))}
        size={36}
      />
      <Text accessibilityLiveRegion="polite" style={styles.value} variant="heading">
        {value}
        {suffix}
      </Text>
      <IconButton
        background={colors.surfaceAlt}
        disabled={value >= max}
        icon="add"
        label={`Augmenter ${label}`}
        onPress={() => onChange(Math.min(max, value + step))}
        size={36}
      />
    </View>
  );
}

export function ToggleRow({
  label,
  description,
  value,
  onChange,
  disabled,
  testID
}: {
  label: string;
  description?: string;
  value: boolean;
  onChange: (next: boolean) => void;
  disabled?: boolean;
  testID?: string;
}) {
  const { colors } = useTheme();
  return (
    <View style={[styles.row, { borderColor: colors.border, backgroundColor: colors.surface }]}>
      <View style={styles.flex}>
        <Text variant="label">{label}</Text>
        {description ? (
          <Text tone="muted" variant="caption">
            {description}
          </Text>
        ) : null}
      </View>
      <Switch
        accessibilityLabel={label}
        disabled={disabled}
        onValueChange={onChange}
        testID={testID}
        thumbColor="#FFFFFF"
        trackColor={{ false: colors.border, true: colors.primary }}
        value={value}
      />
    </View>
  );
}

export function NavRow({
  icon,
  label,
  onPress,
  tone = "default",
  testID
}: {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  onPress: () => void;
  tone?: "default" | "danger";
  testID?: string;
}) {
  const { colors } = useTheme();
  const color = tone === "danger" ? colors.danger : colors.text;
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      style={({ pressed }) => [
        styles.row,
        { borderColor: colors.border, backgroundColor: pressed ? colors.surfaceAlt : colors.surface }
      ]}
      testID={testID}
    >
      <Ionicons color={color} name={icon} size={20} />
      <Text style={[styles.flex, { color }]} variant="label">
        {label}
      </Text>
      <Ionicons color={colors.textSubtle} name="chevron-forward" size={18} />
    </Pressable>
  );
}

export function Badge({ count }: { count: number }) {
  const { colors } = useTheme();
  if (count <= 0) {
    return null;
  }
  return (
    <View style={[styles.badge, { backgroundColor: colors.primary }]}>
      <Text style={{ color: colors.onPrimary }} variant="caption">
        {count > 99 ? "99+" : count}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm,
    minHeight: 56,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs,
    borderRadius: radii.md,
    borderWidth: 1
  },
  flex: { flex: 1 },
  value: { minWidth: 64, textAlign: "center" },
  badge: { minWidth: 20, height: 20, borderRadius: 10, paddingHorizontal: 6, alignItems: "center", justifyContent: "center" }
});
