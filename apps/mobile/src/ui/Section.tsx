import React from "react";
import { Pressable, Switch, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme/ThemeProvider";
import { Text } from "./Text";

export function Section({ title, children }: { title?: string; children: React.ReactNode }) {
  const t = useTheme();
  return (
    <View style={{ gap: t.spacing.xs, marginTop: t.spacing.lg }}>
      {title ? (
        <Text variant="overline" tone="subtle" style={{ marginLeft: 4 }}>
          {title}
        </Text>
      ) : null}
      <View
        style={{
          backgroundColor: t.colors.surface,
          borderRadius: t.radii.lg,
          borderWidth: 1,
          borderColor: t.colors.border,
          overflow: "hidden"
        }}
      >
        {children}
      </View>
    </View>
  );
}

type RowProps = {
  icon?: keyof typeof Ionicons.glyphMap;
  label: string;
  value?: string;
  onPress?: () => void;
  danger?: boolean;
  testID?: string;
};

export function Row({ icon, label, value, onPress, danger, testID }: RowProps) {
  const t = useTheme();
  const color = danger ? t.colors.danger : t.colors.text;
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => ({
        flexDirection: "row",
        alignItems: "center",
        gap: t.spacing.sm,
        paddingHorizontal: t.spacing.md,
        minHeight: 56,
        backgroundColor: pressed ? t.colors.surfaceMuted : "transparent",
        borderBottomWidth: 1,
        borderBottomColor: t.colors.border
      })}
    >
      {icon ? <Ionicons name={icon} size={20} color={danger ? t.colors.danger : t.colors.textMuted} /> : null}
      <Text style={{ flex: 1, color }}>{label}</Text>
      {value ? (
        <Text tone="muted" numberOfLines={1} style={{ maxWidth: "50%" }}>
          {value}
        </Text>
      ) : null}
      {onPress ? <Ionicons name="chevron-forward" size={18} color={t.colors.textSubtle} /> : null}
    </Pressable>
  );
}

type ToggleRowProps = {
  label: string;
  description?: string;
  value: boolean;
  onChange: (next: boolean) => void;
  disabled?: boolean;
};

export function ToggleRow({ label, description, value, onChange, disabled }: ToggleRowProps) {
  const t = useTheme();
  return (
    <View
      style={{
        flexDirection: "row",
        alignItems: "center",
        gap: t.spacing.sm,
        padding: t.spacing.md,
        borderBottomWidth: 1,
        borderBottomColor: t.colors.border
      }}
    >
      <View style={{ flex: 1, gap: 2 }}>
        <Text>{label}</Text>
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
        disabled={disabled}
        trackColor={{ true: t.colors.primary, false: t.colors.borderStrong }}
        thumbColor="#FFFFFF"
      />
    </View>
  );
}

type StepperProps = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  suffix?: string;
  onChange: (next: number) => void;
};

/** Accessible numeric control (no slider dependency needed). */
export function Stepper({ label, value, min, max, step = 1, suffix = "", onChange }: StepperProps) {
  const t = useTheme();
  const btn = (icon: "remove" | "add", next: number, disabled: boolean) => (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${icon === "add" ? "Increase" : "Decrease"} ${label}`}
      disabled={disabled}
      onPress={() => onChange(Math.min(max, Math.max(min, next)))}
      hitSlop={6}
      style={({ pressed }) => ({
        width: 40,
        height: 40,
        borderRadius: 20,
        alignItems: "center",
        justifyContent: "center",
        backgroundColor: pressed ? t.colors.primarySoft : t.colors.surfaceMuted,
        opacity: disabled ? 0.4 : 1
      })}
    >
      <Ionicons name={icon} size={20} color={t.colors.text} />
    </Pressable>
  );
  return (
    <View
      accessibilityRole="adjustable"
      accessibilityLabel={label}
      accessibilityValue={{ min, max, now: value, text: `${value}${suffix}` }}
      style={{
        flexDirection: "row",
        alignItems: "center",
        padding: t.spacing.md,
        gap: t.spacing.sm,
        borderBottomWidth: 1,
        borderBottomColor: t.colors.border
      }}
    >
      <Text style={{ flex: 1 }}>{label}</Text>
      {btn("remove", value - step, value <= min)}
      <Text variant="label" style={{ minWidth: 64, textAlign: "center" }}>
        {value}
        {suffix}
      </Text>
      {btn("add", value + step, value >= max)}
    </View>
  );
}
