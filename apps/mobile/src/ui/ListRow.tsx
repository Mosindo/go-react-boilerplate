import React from "react";
import { Pressable, StyleSheet, Switch, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { spacing, useTheme } from "../theme";
import { Text } from "./Text";

type ListRowProps = {
  icon?: keyof typeof Ionicons.glyphMap;
  title: string;
  subtitle?: string;
  onPress?: () => void;
  destructive?: boolean;
  value?: boolean;
  onValueChange?: (value: boolean) => void;
  testID?: string;
};

export function ListRow({ icon, title, subtitle, onPress, destructive, value, onValueChange, testID }: ListRowProps) {
  const { colors } = useTheme();
  const isToggle = onValueChange !== undefined;
  const tint = destructive ? colors.danger : colors.text;
  const body = (
    <>
      {icon ? <Ionicons name={icon} size={22} color={destructive ? colors.danger : colors.textMuted} /> : null}
      <View style={styles.texts}>
        <Text style={{ color: tint, fontWeight: "500" }}>{title}</Text>
        {subtitle ? (
          <Text variant="caption" tone="muted">
            {subtitle}
          </Text>
        ) : null}
      </View>
      {isToggle ? (
        <Switch
          accessibilityLabel={title}
          value={!!value}
          onValueChange={onValueChange}
          trackColor={{ true: colors.primary, false: colors.border }}
          thumbColor="#FFFFFF"
        />
      ) : onPress ? (
        <Ionicons name="chevron-forward" size={18} color={colors.textSubtle} />
      ) : null}
    </>
  );
  if (isToggle || !onPress) {
    return (
      <View style={styles.row} testID={testID}>
        {body}
      </View>
    );
  }
  return (
    <Pressable
      accessibilityRole="button"
      onPress={onPress}
      testID={testID}
      style={({ pressed }) => [styles.row, pressed ? { backgroundColor: colors.surfaceMuted } : null]}
    >
      {body}
    </Pressable>
  );
}

export function ListSection({ title, children }: { title?: string; children: React.ReactNode }) {
  const { colors } = useTheme();
  return (
    <View style={styles.section}>
      {title ? (
        <Text variant="overline" tone="subtle" style={styles.sectionTitle}>
          {title}
        </Text>
      ) : null}
      <View style={[styles.card, { backgroundColor: colors.surface, borderColor: colors.border }]}>{children}</View>
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm + 2,
    minHeight: 56
  },
  texts: { flex: 1, gap: 2 },
  section: { gap: spacing.xs },
  sectionTitle: { paddingHorizontal: spacing.xs },
  card: { borderRadius: 18, borderWidth: 1, overflow: "hidden" }
});
