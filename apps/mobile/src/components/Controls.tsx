import React from "react";
import { Modal, Pressable, StyleSheet, Switch, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { MODAL_ANIMATION } from "../theme/motion";
import { useTheme } from "../theme/ThemeProvider";
import { Button } from "./Button";
import { Text } from "./Text";

type StepperProps = {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  unit?: string;
  onChange: (value: number) => void;
  testID?: string;
};

export function Stepper({ label, value, min, max, step = 1, unit, onChange, testID }: StepperProps) {
  const { colors, radii, spacing } = useTheme();
  const btn = (icon: "remove" | "add", next: number, disabled: boolean, a11y: string) => (
    <Pressable
      onPress={() => onChange(next)}
      disabled={disabled}
      accessibilityRole="button"
      accessibilityLabel={a11y}
      hitSlop={8}
      testID={testID ? `${testID}-${icon}` : undefined}
      style={[styles.stepBtn, { backgroundColor: colors.surfaceMuted, opacity: disabled ? 0.4 : 1 }]}
    >
      <Ionicons name={icon} size={20} color={colors.text} />
    </Pressable>
  );
  return (
    <View
      style={[styles.row, { paddingVertical: spacing.sm, borderRadius: radii.md }]}
      accessibilityLabel={`${label} : ${value}${unit ?? ""}`}
    >
      <Text variant="bodyStrong" style={styles.flex}>
        {label}
      </Text>
      {btn("remove", Math.max(min, value - step), value <= min, `Diminuer ${label}`)}
      <Text variant="bodyStrong" style={styles.value} testID={testID ? `${testID}-value` : undefined}>
        {value}
        {unit ?? ""}
      </Text>
      {btn("add", Math.min(max, value + step), value >= max, `Augmenter ${label}`)}
    </View>
  );
}

type ToggleProps = {
  label: string;
  description?: string;
  value: boolean;
  onChange: (value: boolean) => void;
  testID?: string;
};

export function ToggleRow({ label, description, value, onChange, testID }: ToggleProps) {
  const { colors, spacing } = useTheme();
  return (
    <View style={[styles.row, { paddingVertical: spacing.sm }]}>
      <View style={styles.flex}>
        <Text variant="bodyStrong">{label}</Text>
        {description ? (
          <Text variant="caption" color="textMuted">
            {description}
          </Text>
        ) : null}
      </View>
      <Switch
        value={value}
        onValueChange={onChange}
        accessibilityLabel={label}
        testID={testID}
        trackColor={{ true: colors.primary, false: colors.border }}
        thumbColor={colors.surface}
      />
    </View>
  );
}

type RowProps = {
  icon: keyof typeof Ionicons.glyphMap;
  label: string;
  onPress: () => void;
  tone?: "default" | "danger";
  testID?: string;
};

export function ListRow({ icon, label, onPress, tone = "default", testID }: RowProps) {
  const { colors, spacing } = useTheme();
  const color = tone === "danger" ? colors.danger : colors.text;
  return (
    <Pressable
      onPress={onPress}
      accessibilityRole="button"
      accessibilityLabel={label}
      testID={testID}
      style={({ pressed }) => [styles.row, { paddingVertical: spacing.md, opacity: pressed ? 0.6 : 1 }]}
    >
      <Ionicons name={icon} size={20} color={color} style={{ marginRight: spacing.sm }} />
      <Text variant="bodyStrong" style={[styles.flex, { color }]}>
        {label}
      </Text>
      <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} />
    </Pressable>
  );
}

export function Card({ children, title }: { children: React.ReactNode; title?: string }) {
  const { colors, radii, spacing } = useTheme();
  return (
    <View
      style={{
        backgroundColor: colors.surface,
        borderRadius: radii.lg,
        borderWidth: 1,
        borderColor: colors.border,
        paddingHorizontal: spacing.md,
        paddingVertical: spacing.sm,
        marginBottom: spacing.md
      }}
    >
      {title ? (
        <Text variant="micro" color="textMuted" style={{ marginTop: spacing.xs, marginBottom: spacing.xxs }}>
          {title}
        </Text>
      ) : null}
      {children}
    </View>
  );
}

type DialogProps = {
  visible: boolean;
  title: string;
  message?: string;
  confirmLabel: string;
  cancelLabel?: string;
  destructive?: boolean;
  loading?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
  children?: React.ReactNode;
  confirmDisabled?: boolean;
};

/** Cross-platform confirmation dialog (Alert has no buttons on web). */
export function Dialog({
  visible,
  title,
  message,
  confirmLabel,
  cancelLabel = "Annuler",
  destructive,
  loading,
  onConfirm,
  onCancel,
  children,
  confirmDisabled
}: DialogProps) {
  const { colors, radii, spacing } = useTheme();
  return (
    <Modal visible={visible} transparent animationType={MODAL_ANIMATION} onRequestClose={onCancel}>
      <View style={[styles.backdrop, { backgroundColor: colors.overlay }]}>
        <View
          accessibilityViewIsModal
          style={[styles.dialog, { backgroundColor: colors.surface, borderRadius: radii.lg, padding: spacing.lg }]}
        >
          <Text variant="heading">{title}</Text>
          {message ? (
            <Text color="textMuted" style={{ marginTop: spacing.xs }}>
              {message}
            </Text>
          ) : null}
          {children ? <View style={{ marginTop: spacing.md }}>{children}</View> : null}
          <View style={{ marginTop: spacing.lg }}>
            <Button
              label={confirmLabel}
              onPress={onConfirm}
              variant={destructive ? "danger" : "primary"}
              loading={loading}
              disabled={confirmDisabled}
              testID="dialog-confirm"
            />
            <Button
              label={cancelLabel}
              onPress={onCancel}
              variant="ghost"
              style={{ marginTop: spacing.xs }}
              testID="dialog-cancel"
            />
          </View>
        </View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  flex: { flex: 1 },
  row: { flexDirection: "row", alignItems: "center" },
  stepBtn: { width: 36, height: 36, borderRadius: 18, alignItems: "center", justifyContent: "center" },
  value: { minWidth: 64, textAlign: "center" },
  backdrop: { flex: 1, alignItems: "center", justifyContent: "center", padding: 24 },
  dialog: { width: "100%", maxWidth: 420 }
});
