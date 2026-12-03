import React from "react";
import { ActivityIndicator, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme/ThemeProvider";
import { Button } from "./Button";
import { AppText } from "./Text";

export function LoadingState({ label }: { label?: string }) {
  const t = useTheme();
  return (
    <View accessibilityLabel={label ?? "Chargement"} accessibilityRole="progressbar" style={styles.center}>
      <ActivityIndicator color={t.colors.primary} size="large" />
      {label ? (
        <AppText tone="muted" variant="label">
          {label}
        </AppText>
      ) : null}
    </View>
  );
}

type EmptyProps = {
  icon: keyof typeof Ionicons.glyphMap;
  title: string;
  body?: string;
  actionLabel?: string;
  onAction?: () => void;
  testID?: string;
};

export function EmptyState({ icon, title, body, actionLabel, onAction, testID }: EmptyProps) {
  const t = useTheme();
  return (
    <View style={styles.center} testID={testID}>
      <View style={[styles.halo, { backgroundColor: t.colors.primarySoft }]}>
        <Ionicons color={t.colors.primary} name={icon} size={34} />
      </View>
      <AppText align="center" variant="title">
        {title}
      </AppText>
      {body ? (
        <AppText align="center" style={styles.body} tone="muted">
          {body}
        </AppText>
      ) : null}
      {actionLabel && onAction ? <Button label={actionLabel} onPress={onAction} variant="secondary" /> : null}
    </View>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <EmptyState
      actionLabel={onRetry ? "Réessayer" : undefined}
      body={message}
      icon="cloud-offline-outline"
      onAction={onRetry}
      title="Oups"
    />
  );
}

const styles = StyleSheet.create({
  center: { flex: 1, alignItems: "center", justifyContent: "center", gap: 14, padding: 28 },
  halo: { width: 76, height: 76, borderRadius: 38, alignItems: "center", justifyContent: "center", marginBottom: 6 },
  body: { maxWidth: 340 }
});
