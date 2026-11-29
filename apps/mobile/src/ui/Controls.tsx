import React, { type ReactNode } from "react";
import { Platform, Pressable, StyleSheet, Switch, View } from "react-native";
import { useTheme } from "../theme";
import { Icon, type IconName } from "./Icon";
import { IconButton } from "./IconButton";
import { Text } from "./Text";

export function Stepper({
  label,
  value,
  min,
  max,
  step = 1,
  suffix,
  onChange,
  testID
}: {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  suffix?: string;
  onChange: (value: number) => void;
  testID?: string;
}) {
  const { colors, radii } = useTheme();
  return (
    <View style={[styles.stepper, { backgroundColor: colors.surface, borderColor: colors.border, borderRadius: radii.md }]} testID={testID}>
      <Text variant="label" tone="muted" style={styles.flex}>
        {label}
      </Text>
      <IconButton
        icon="remove"
        label={`Diminuer ${label}`}
        size={36}
        variant="surface"
        disabled={value <= min}
        onPress={() => onChange(Math.max(min, value - step))}
      />
      <Text variant="subheading" style={styles.value} accessibilityLiveRegion="polite">
        {value}
        {suffix ?? ""}
      </Text>
      <IconButton
        icon="add"
        label={`Augmenter ${label}`}
        size={36}
        variant="surface"
        disabled={value >= max}
        onPress={() => onChange(Math.min(max, value + step))}
      />
    </View>
  );
}

export function SwitchRow({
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
  onChange: (value: boolean) => void;
  disabled?: boolean;
  testID?: string;
}) {
  const { colors } = useTheme();
  return (
    <View style={styles.row}>
      <View style={styles.flex}>
        <Text variant="bodyStrong">{label}</Text>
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
        trackColor={{ true: colors.accent, false: colors.borderStrong }}
        thumbColor={colors.surface}
        testID={testID}
        // react-native-web colors the active thumb separately.
        {...(Platform.OS === "web" ? ({ activeThumbColor: colors.surface } as object) : null)}
      />
    </View>
  );
}

export function ListRow({
  icon,
  label,
  value,
  onPress,
  destructive,
  right,
  testID
}: {
  icon?: IconName;
  label: string;
  value?: string;
  onPress?: () => void;
  destructive?: boolean;
  right?: ReactNode;
  testID?: string;
}) {
  const { colors } = useTheme();
  return (
    <Pressable
      accessibilityRole={onPress ? "button" : undefined}
      disabled={!onPress}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [styles.row, { opacity: pressed ? 0.7 : 1 }]}
    >
      {icon ? <Icon name={icon} size={20} color={destructive ? colors.danger : colors.textMuted} /> : null}
      <Text variant="body" tone={destructive ? "danger" : "default"} style={styles.flex}>
        {label}
      </Text>
      {value ? (
        <Text variant="caption" tone="muted">
          {value}
        </Text>
      ) : null}
      {right ?? (onPress ? <Icon name="chevron-forward" size={18} color={colors.textSubtle} /> : null)}
    </Pressable>
  );
}

export function Card({ children, padded = true }: { children: ReactNode; padded?: boolean }) {
  const { colors, radii, spacing } = useTheme();
  return (
    <View
      style={{
        backgroundColor: colors.surface,
        borderRadius: radii.lg,
        borderColor: colors.border,
        borderWidth: StyleSheet.hairlineWidth,
        padding: padded ? spacing.md : 0,
        gap: spacing.xs
      }}
    >
      {children}
    </View>
  );
}

export function SectionTitle({ children }: { children: string }) {
  return (
    <Text variant="label" tone="muted" style={styles.section} accessibilityRole="header">
      {children.toUpperCase()}
    </Text>
  );
}

export function ProgressBar({ progress }: { progress: number }) {
  const { colors } = useTheme();
  return (
    <View
      style={[styles.track, { backgroundColor: colors.surfaceMuted }]}
      accessibilityRole="progressbar"
      accessibilityValue={{ min: 0, max: 100, now: Math.round(progress * 100) }}
    >
      <View style={[styles.fill, { backgroundColor: colors.accent, width: `${Math.max(4, progress * 100)}%` }]} />
    </View>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  stepper: { flexDirection: "row", alignItems: "center", gap: 10, padding: 10, borderWidth: 1 },
  value: { minWidth: 58, textAlign: "center" },
  row: { flexDirection: "row", alignItems: "center", gap: 12, paddingVertical: 12, minHeight: 48 },
  section: { letterSpacing: 1, marginTop: 20, marginBottom: 6, fontSize: 12 },
  track: { height: 6, borderRadius: 3, overflow: "hidden" },
  fill: { height: "100%", borderRadius: 3 }
});
