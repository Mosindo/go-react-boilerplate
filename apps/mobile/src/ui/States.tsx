import { Ionicons } from "@expo/vector-icons";
import React from "react";
import { ActivityIndicator, StyleSheet, View } from "react-native";
import { useTheme } from "../theme/ThemeProvider";
import { Button } from "./Button";
import { Text } from "./Text";

export function Loading({ label }: { label?: string }) {
  const { colors } = useTheme();
  return (
    <View style={styles.center} accessibilityLabel={label ?? "Chargement"} accessibilityRole="progressbar">
      <ActivityIndicator size="large" color={colors.primary} />
      {label ? (
        <Text variant="label" tone="muted">
          {label}
        </Text>
      ) : null}
    </View>
  );
}

export function EmptyState({
  icon,
  title,
  body,
  actionLabel,
  onAction,
  testID
}: {
  icon: keyof typeof Ionicons.glyphMap;
  title: string;
  body?: string;
  actionLabel?: string;
  onAction?: () => void;
  testID?: string;
}) {
  const { colors } = useTheme();
  return (
    <View style={styles.center} testID={testID}>
      <View style={[styles.badge, { backgroundColor: colors.primarySoft }]}>
        <Ionicons name={icon} size={30} color={colors.primary} />
      </View>
      <Text variant="title" center>
        {title}
      </Text>
      {body ? (
        <Text tone="muted" center style={styles.body}>
          {body}
        </Text>
      ) : null}
      {actionLabel && onAction ? <Button label={actionLabel} onPress={onAction} variant="secondary" size="md" /> : null}
    </View>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <EmptyState
      icon="cloud-offline-outline"
      title="Oups"
      body={message}
      actionLabel={onRetry ? "Réessayer" : undefined}
      onAction={onRetry}
    />
  );
}

export function Banner({ message, tone = "error" }: { message: string; tone?: "error" | "info" }) {
  const { colors, radii } = useTheme();
  return (
    <View
      accessibilityLiveRegion="polite"
      style={[styles.banner, { borderRadius: radii.md, backgroundColor: tone === "error" ? colors.dangerSoft : colors.primarySoft }]}
    >
      <Ionicons
        name={tone === "error" ? "alert-circle-outline" : "information-circle-outline"}
        size={18}
        color={tone === "error" ? colors.danger : colors.primary}
      />
      <Text variant="label" style={{ flex: 1, color: tone === "error" ? colors.danger : colors.text }}>
        {message}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  center: { flex: 1, alignItems: "center", justifyContent: "center", gap: 14, padding: 28 },
  badge: { width: 72, height: 72, borderRadius: 36, alignItems: "center", justifyContent: "center", marginBottom: 4 },
  body: { maxWidth: 320, marginBottom: 6 },
  banner: { flexDirection: "row", alignItems: "center", gap: 10, padding: 12 }
});
