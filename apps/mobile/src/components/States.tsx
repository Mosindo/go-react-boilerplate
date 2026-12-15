import React, { useEffect, useRef } from "react";
import { ActivityIndicator, Animated, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useTheme } from "../theme/ThemeProvider";
import { Button } from "./Button";
import { Text } from "./Text";

export function LoadingState({ label }: { label?: string }) {
  const { colors, spacing } = useTheme();
  return (
    <View style={styles.center} accessibilityRole="progressbar" accessibilityLabel={label ?? "Chargement"}>
      <ActivityIndicator size="large" color={colors.primary} />
      {label ? (
        <Text variant="caption" color="textMuted" style={{ marginTop: spacing.sm }}>
          {label}
        </Text>
      ) : null}
    </View>
  );
}

type EmptyProps = {
  icon: keyof typeof Ionicons.glyphMap;
  title: string;
  message?: string;
  actionLabel?: string;
  onAction?: () => void;
  testID?: string;
};

export function EmptyState({ icon, title, message, actionLabel, onAction, testID }: EmptyProps) {
  const { colors, spacing } = useTheme();
  const fade = useRef(new Animated.Value(0)).current;
  useEffect(() => {
    Animated.timing(fade, { toValue: 1, duration: 280, useNativeDriver: true }).start();
  }, [fade]);
  return (
    <Animated.View style={[styles.center, { opacity: fade, padding: spacing.xl }]} testID={testID}>
      <View style={[styles.iconWrap, { backgroundColor: colors.primarySoft }]}>
        <Ionicons name={icon} size={30} color={colors.primary} />
      </View>
      <Text variant="heading" align="center" style={{ marginTop: spacing.md }}>
        {title}
      </Text>
      {message ? (
        <Text color="textMuted" align="center" style={{ marginTop: spacing.xs, maxWidth: 320 }}>
          {message}
        </Text>
      ) : null}
      {actionLabel && onAction ? (
        <Button label={actionLabel} onPress={onAction} variant="secondary" compact style={{ marginTop: spacing.lg }} />
      ) : null}
    </Animated.View>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <EmptyState
      icon="cloud-offline-outline"
      title="Oups"
      message={message}
      actionLabel={onRetry ? "Réessayer" : undefined}
      onAction={onRetry}
    />
  );
}

export function InlineError({ message }: { message: string | null }) {
  const { colors, radii, spacing } = useTheme();
  if (!message) {
    return null;
  }
  return (
    <View
      style={{ backgroundColor: colors.dangerSoft, borderRadius: radii.md, padding: spacing.sm, marginBottom: spacing.md }}
      accessibilityRole="alert"
    >
      <Text variant="caption" color="danger">
        {message}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  center: { flex: 1, alignItems: "center", justifyContent: "center" },
  iconWrap: { width: 68, height: 68, borderRadius: 34, alignItems: "center", justifyContent: "center" }
});
