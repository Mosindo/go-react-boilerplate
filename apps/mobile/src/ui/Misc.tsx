import React, { type ReactNode } from "react";
import { Pressable, StyleSheet, Switch, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme";
import { Text } from "./Text";

export function CountBadge({ count }: { count: number }) {
  const { colors } = useTheme();
  if (count <= 0) return null;
  return (
    <View style={[styles.badge, { backgroundColor: colors.primary }]} accessibilityLabel={`${count} non lus`}>
      <Text variant="caption" weight="700" style={{ color: colors.primaryText }}>
        {count > 99 ? "99+" : count}
      </Text>
    </View>
  );
}

export function DemoBadge() {
  const { colors } = useTheme();
  return (
    <View style={[styles.demo, { backgroundColor: colors.accent }]}>
      <Text variant="caption" weight="700" style={{ color: colors.surface }}>
        Profil de démonstration
      </Text>
    </View>
  );
}

export function Card({ children, padded = true }: { children: ReactNode; padded?: boolean }) {
  const { colors, radii, spacing } = useTheme();
  return (
    <View
      style={[
        styles.card,
        { backgroundColor: colors.surface, borderColor: colors.border, borderRadius: radii.lg },
        padded ? { padding: spacing.md } : null
      ]}
    >
      {children}
    </View>
  );
}

export function SectionTitle({ children }: { children: ReactNode }) {
  return (
    <Text variant="caption" tone="muted" weight="600" style={styles.section}>
      {children}
    </Text>
  );
}

type RowProps = {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  description?: string;
  onPress?: () => void;
  danger?: boolean;
  right?: ReactNode;
  testID?: string;
};

export function Row({ icon, label, description, onPress, danger, right, testID }: RowProps) {
  const { colors } = useTheme();
  const color = danger ? colors.danger : colors.text;
  const content = (
    <>
      <Ionicons name={icon} size={22} color={color} />
      <View style={styles.rowText}>
        <Text weight="500" style={{ color }}>
          {label}
        </Text>
        {description ? (
          <Text variant="caption" tone="muted">
            {description}
          </Text>
        ) : null}
      </View>
      {right ?? (onPress ? <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} /> : null)}
    </>
  );
  if (!onPress) {
    // A plain container: a disabled Pressable would mark nested controls
    // (e.g. a Switch) as disabled for assistive technologies.
    return (
      <View style={styles.row} testID={testID}>
        {content}
      </View>
    );
  }
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [styles.row, pressed ? { opacity: 0.7 } : null]}
    >
      {content}
    </Pressable>
  );
}

type SwitchRowProps = Omit<RowProps, "onPress" | "right"> & {
  value: boolean;
  onChange: (value: boolean) => void;
  disabled?: boolean;
};

export function SwitchRow({ value, onChange, disabled, ...row }: SwitchRowProps) {
  const { colors } = useTheme();
  return (
    <Row
      {...row}
      right={
        <Switch
          value={value}
          onValueChange={onChange}
          disabled={disabled}
          accessibilityLabel={row.label}
          trackColor={{ true: colors.primary, false: colors.border }}
          thumbColor={colors.surface}
          // react-native-web only: thumb colour when switched on.
          {...({ activeThumbColor: colors.surface } as object)}
        />
      }
    />
  );
}

type StepperProps = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  suffix?: string;
  onChange: (v: number) => void;
};

export function Stepper({ label, value, min, max, step = 1, suffix = "", onChange }: StepperProps) {
  const { colors, radii } = useTheme();
  const button = (icon: "remove" | "add", next: number, disabled: boolean) => (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${icon === "add" ? "Augmenter" : "Diminuer"} ${label}`}
      disabled={disabled}
      onPress={() => onChange(Math.min(max, Math.max(min, next)))}
      style={[styles.stepButton, { borderColor: colors.border, borderRadius: radii.pill, opacity: disabled ? 0.4 : 1 }]}
    >
      <Ionicons name={icon} size={20} color={colors.text} />
    </Pressable>
  );
  return (
    <View style={styles.stepper}>
      <Text tone="muted" variant="label" style={styles.rowText}>
        {label}
      </Text>
      {button("remove", value - step, value <= min)}
      <Text weight="600" style={styles.stepValue} accessibilityLabel={`${label} : ${value}${suffix}`}>
        {value}
        {suffix}
      </Text>
      {button("add", value + step, value >= max)}
    </View>
  );
}

const styles = StyleSheet.create({
  badge: {
    minWidth: 20,
    height: 20,
    borderRadius: 10,
    paddingHorizontal: 6,
    alignItems: "center",
    justifyContent: "center"
  },
  demo: { alignSelf: "flex-start", paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999 },
  card: { borderWidth: 1, overflow: "hidden" },
  section: { textTransform: "uppercase", letterSpacing: 1, marginTop: 24, marginBottom: 8 },
  row: { flexDirection: "row", alignItems: "center", gap: 14, paddingVertical: 14 },
  rowText: { flex: 1, gap: 2 },
  stepper: { flexDirection: "row", alignItems: "center", gap: 12, paddingVertical: 8 },
  stepButton: { width: 40, height: 40, borderWidth: 1, alignItems: "center", justifyContent: "center" },
  stepValue: { minWidth: 64, textAlign: "center" }
});
