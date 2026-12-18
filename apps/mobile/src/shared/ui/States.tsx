import React from "react";
import { ActivityIndicator, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { Button } from "./Button";
import { Text } from "./Text";
import { colors, spacing } from "./tokens";

type IconName = React.ComponentProps<typeof Ionicons>["name"];

export function LoadingState({ label = "Chargement…" }: { label?: string }) {
  return (
    <View accessibilityLabel={label} accessibilityRole="progressbar" style={styles.center}>
      <ActivityIndicator color={colors.primary} size="large" />
      <Text tone="muted" variant="caption">
        {label}
      </Text>
    </View>
  );
}

type EmptyStateProps = {
  icon: IconName;
  title: string;
  message?: string;
  actionLabel?: string;
  onAction?: () => void;
  testID?: string;
};

export function EmptyState({ icon, title, message, actionLabel, onAction, testID }: EmptyStateProps) {
  return (
    <View style={styles.center} testID={testID}>
      <View style={styles.iconWrap}>
        <Ionicons color={colors.primary} name={icon} size={34} />
      </View>
      <Text center variant="heading">
        {title}
      </Text>
      {message ? (
        <Text center tone="muted">
          {message}
        </Text>
      ) : null}
      {actionLabel && onAction ? <Button compact label={actionLabel} onPress={onAction} variant="secondary" /> : null}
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
      title="Un souci est survenu"
    />
  );
}

const styles = StyleSheet.create({
  center: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    padding: spacing.xxl,
    gap: spacing.md
  },
  iconWrap: {
    width: 72,
    height: 72,
    borderRadius: 36,
    backgroundColor: colors.primarySoft,
    alignItems: "center",
    justifyContent: "center",
    marginBottom: spacing.xs
  }
});
