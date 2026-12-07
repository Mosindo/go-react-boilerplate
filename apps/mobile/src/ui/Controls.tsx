import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { Pressable, StyleSheet, Switch, View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

/** Accessible numeric stepper (used for age range and distance). */
export function Stepper({
  label,
  value,
  min,
  max,
  step = 1,
  unit,
  onChange
}: {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  unit?: string;
  onChange: (v: number) => void;
}) {
  const { colors, radii } = useTheme();
  const btn = (icon: "remove" | "add", next: number, disabled: boolean, a11y: string) => (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={a11y}
      disabled={disabled}
      onPress={() => onChange(Math.min(max, Math.max(min, next)))}
      hitSlop={6}
      style={({ pressed }) => [
        styles.stepBtn,
        { borderColor: colors.border, backgroundColor: colors.surface, opacity: disabled ? 0.35 : pressed ? 0.7 : 1 }
      ]}
    >
      <Ionicons name={icon} size={20} color={colors.text} />
    </Pressable>
  );
  return (
    <View style={[styles.row, { borderColor: colors.border, borderRadius: radii.md, backgroundColor: colors.surface }]}>
      <Text variant="label" style={styles.flex}>
        {label}
      </Text>
      {btn("remove", value - step, value <= min, `Diminuer ${label}`)}
      <Text variant="heading" style={styles.value} accessibilityLabel={`${label} : ${value} ${unit ?? ""}`}>
        {value}
        {unit ? ` ${unit}` : ""}
      </Text>
      {btn("add", value + step, value >= max, `Augmenter ${label}`)}
    </View>
  );
}

export function ToggleRow({
  label,
  description,
  value,
  onChange
}: {
  label: string;
  description?: string;
  value: boolean;
  onChange: (v: boolean) => void;
}) {
  const { colors } = useTheme();
  return (
    <View style={styles.toggle}>
      <View style={styles.flex}>
        <Text variant="body">{label}</Text>
        {description ? (
          <Text variant="caption" tone="muted">
            {description}
          </Text>
        ) : null}
      </View>
      <Switch
        accessibilityLabel={label}
        value={value}
        onValueChange={onChange}
        trackColor={{ true: colors.primary, false: colors.border }}
        thumbColor="#FFFFFF"
      />
    </View>
  );
}

export function ListRow({
  icon,
  label,
  onPress,
  danger,
  value,
  testID
}: {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  onPress: () => void;
  danger?: boolean;
  value?: string;
  testID?: string;
}) {
  const { colors } = useTheme();
  return (
    <Pressable
      testID={testID}
      accessibilityRole="button"
      onPress={onPress}
      style={({ pressed }) => [styles.listRow, { opacity: pressed ? 0.6 : 1 }]}
    >
      <Ionicons name={icon} size={22} color={danger ? colors.danger : colors.textMuted} />
      <Text style={[styles.flex, danger ? { color: colors.danger } : null]}>{label}</Text>
      {value ? (
        <Text variant="label" tone="muted">
          {value}
        </Text>
      ) : null}
      <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} />
    </Pressable>
  );
}

export function Card({ children, style }: { children: React.ReactNode; style?: object }) {
  const { colors, radii } = useTheme();
  return (
    <View
      style={[{ backgroundColor: colors.surface, borderRadius: radii.lg, borderWidth: 1, borderColor: colors.border, padding: 16 }, style]}
    >
      {children}
    </View>
  );
}

export function Logo({ size = 40 }: { size?: number }) {
  const { colors, fonts } = useTheme();
  return (
    <View style={styles.logo} accessibilityRole="header" accessibilityLabel="Lueur">
      <View
        style={{ width: size * 0.32, height: size * 0.32, borderRadius: size, backgroundColor: colors.primary, marginTop: size * 0.12 }}
      />
      <Text style={{ fontFamily: fonts.display, fontSize: size, lineHeight: size * 1.15, color: colors.text, letterSpacing: -1 }}>
        lueur
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  row: { flexDirection: "row", alignItems: "center", gap: 12, paddingVertical: 10, paddingHorizontal: 14, borderWidth: 1 },
  stepBtn: { width: 38, height: 38, borderRadius: 19, borderWidth: 1, alignItems: "center", justifyContent: "center" },
  value: { minWidth: 64, textAlign: "center" },
  toggle: { flexDirection: "row", alignItems: "center", gap: 12, paddingVertical: 12 },
  listRow: { flexDirection: "row", alignItems: "center", gap: 14, paddingVertical: 15 },
  logo: { flexDirection: "row", alignItems: "flex-start", gap: 6 }
});
