import React from "react";
import { ActivityIndicator, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useStyles, useTheme } from "../theme/ThemeProvider";
import type { Theme } from "../theme/theme";
import { Button } from "./Button";
import { Text } from "./Text";

export function LoadingState({ label }: { label?: string }) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  return (
    <View accessibilityLabel={label ?? "Chargement"} style={styles.center}>
      <ActivityIndicator color={theme.colors.primary} size="large" />
      {label ? (
        <Text color="textMuted" variant="caption">
          {label}
        </Text>
      ) : null}
    </View>
  );
}

type EmptyStateProps = {
  icon: keyof typeof Ionicons.glyphMap;
  title: string;
  message?: string;
  actionLabel?: string;
  onAction?: () => void;
  testID?: string;
};

export function EmptyState({ icon, title, message, actionLabel, onAction, testID }: EmptyStateProps) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  return (
    <View style={styles.center} testID={testID}>
      <View style={styles.badge}>
        <Ionicons color={theme.colors.primary} name={icon} size={30} />
      </View>
      <Text align="center" variant="heading">
        {title}
      </Text>
      {message ? (
        <Text align="center" color="textMuted">
          {message}
        </Text>
      ) : null}
      {actionLabel && onAction ? <Button label={actionLabel} onPress={onAction} variant="secondary" /> : null}
    </View>
  );
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <EmptyState
      actionLabel={onRetry ? "Réessayer" : undefined}
      icon="cloud-offline-outline"
      message={message}
      onAction={onRetry}
      title="Oups, un souci de connexion"
    />
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    center: { flex: 1, alignItems: "center", justifyContent: "center", padding: t.spacing.xl, gap: t.spacing.sm },
    badge: {
      width: 68,
      height: 68,
      borderRadius: 34,
      backgroundColor: t.colors.primarySoft,
      alignItems: "center",
      justifyContent: "center",
      marginBottom: t.spacing.xs
    }
  });
