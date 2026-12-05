import React from "react";
import { Pressable, StyleSheet, Switch, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { colors, spacing } from "../theme/tokens";
import type { IconName } from "./IconButton";
import { Text } from "./Text";

type Props = {
  icon?: IconName;
  title: string;
  subtitle?: string;
  onPress?: () => void;
  danger?: boolean;
  toggle?: { value: boolean; onChange: (value: boolean) => void; disabled?: boolean };
  testID?: string;
};

export function ListRow({ icon, title, subtitle, onPress, danger, toggle, testID }: Props) {
  const content = (
    <>
      {icon ? <Ionicons name={icon} size={20} color={danger ? colors.danger : colors.textMuted} /> : null}
      <View style={styles.texts}>
        <Text variant="label" tone={danger ? "danger" : "default"}>
          {title}
        </Text>
        {subtitle ? (
          <Text variant="caption" tone="muted">
            {subtitle}
          </Text>
        ) : null}
      </View>
      {toggle ? (
        <Switch
          value={toggle.value}
          onValueChange={toggle.onChange}
          disabled={toggle.disabled}
          trackColor={{ true: colors.accent, false: colors.borderStrong }}
          thumbColor={colors.text}
          accessibilityLabel={title}
          testID={testID ? `${testID}-switch` : undefined}
        />
      ) : onPress ? (
        <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} />
      ) : null}
    </>
  );
  if (!onPress) {
    return <View style={styles.row}>{content}</View>;
  }
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={title}
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [styles.row, pressed ? styles.pressed : null]}
    >
      {content}
    </Pressable>
  );
}

export function Section({ title, children }: { title?: string; children: React.ReactNode }) {
  return (
    <View style={styles.section}>
      {title ? (
        <Text variant="micro" tone="subtle" style={styles.sectionTitle}>
          {title.toUpperCase()}
        </Text>
      ) : null}
      <View style={styles.card}>{children}</View>
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    minHeight: 56
  },
  pressed: { backgroundColor: colors.surfacePressed },
  texts: { flex: 1, gap: 2 },
  section: { gap: spacing.xs },
  sectionTitle: { paddingHorizontal: spacing.xs },
  card: {
    backgroundColor: colors.surface,
    borderRadius: 18,
    borderWidth: 1,
    borderColor: colors.border,
    overflow: "hidden"
  }
});
