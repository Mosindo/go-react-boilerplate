import React from "react";
import { ActivityIndicator, StyleSheet, View } from "react-native";
import { useTheme } from "../../theme";
import { Button } from "./Button";
import { Text } from "./Text";

export function Loading({ label, testID }: { label?: string; testID?: string }) {
  const { colors, spacing } = useTheme();
  return (
    <View style={[styles.center, { padding: spacing.xl }]} testID={testID} accessibilityRole="progressbar">
      <ActivityIndicator color={colors.accent} size="large" />
      {label ? (
        <Text tone="muted" style={{ marginTop: spacing.md }} align="center">
          {label}
        </Text>
      ) : null}
    </View>
  );
}

export type EmptyStateProps = {
  glyph?: string;
  title: string;
  message?: string;
  actionLabel?: string;
  onAction?: () => void;
  secondaryActionLabel?: string;
  onSecondaryAction?: () => void;
  testID?: string;
};

export function EmptyState({
  glyph = "✦",
  title,
  message,
  actionLabel,
  onAction,
  secondaryActionLabel,
  onSecondaryAction,
  testID
}: EmptyStateProps) {
  const { colors, spacing } = useTheme();
  return (
    <View style={[styles.center, { padding: spacing.xxl }]} testID={testID}>
      <View style={[styles.glyph, { backgroundColor: colors.accentSoft }]}>
        <Text variant="title" tone="accent">
          {glyph}
        </Text>
      </View>
      <Text variant="heading" align="center" style={{ marginTop: spacing.lg }}>
        {title}
      </Text>
      {message ? (
        <Text tone="muted" align="center" style={{ marginTop: spacing.xs, maxWidth: 320 }}>
          {message}
        </Text>
      ) : null}
      {actionLabel && onAction ? (
        <Button label={actionLabel} onPress={onAction} variant="secondary" style={{ marginTop: spacing.xl }} />
      ) : null}
      {secondaryActionLabel && onSecondaryAction ? (
        <Button label={secondaryActionLabel} onPress={onSecondaryAction} variant="ghost" style={{ marginTop: spacing.sm }} />
      ) : null}
    </View>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <EmptyState glyph="!" title="Something went wrong" message={message} actionLabel={onRetry ? "Try again" : undefined} onAction={onRetry} />
  );
}

export function InlineError({ message }: { message: string | null | undefined }) {
  const { colors, radii, spacing } = useTheme();
  if (!message) {
    return null;
  }
  return (
    <View
      accessibilityLiveRegion="polite"
      style={{ backgroundColor: colors.dangerSoft, borderRadius: radii.sm, padding: spacing.sm, marginVertical: spacing.xs }}
    >
      <Text variant="label" tone="danger">
        {message}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  center: { flex: 1, alignItems: "center", justifyContent: "center" },
  glyph: { width: 72, height: 72, borderRadius: 36, alignItems: "center", justifyContent: "center" }
});
