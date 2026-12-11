import React from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { Text, colors, radii, shadows, spacing } from "../ui";
import { clearGlobalError, useGlobalFeedback } from "./store";
import { dismissToast, useToast } from "./toast";

/** Renders the global error banner and transient toasts above the navigation tree. */
export function FeedbackHost() {
  const { error } = useGlobalFeedback();
  const toast = useToast();
  const insets = useSafeAreaInsets();

  return (
    <View pointerEvents="box-none" style={[styles.host, { top: insets.top + spacing.sm }]}>
      {error ? (
        <Pressable accessibilityLiveRegion="polite" accessibilityRole="alert" onPress={clearGlobalError} style={[styles.card, styles.error]}>
          <Text weight="bold">Connexion</Text>
          <Text tone="muted" variant="caption">
            {error} (touchez pour fermer)
          </Text>
        </Pressable>
      ) : null}
      {toast ? (
        <Pressable
          accessibilityLiveRegion="polite"
          key={toast.id}
          onPress={dismissToast}
          style={[styles.card, toast.tone === "danger" ? styles.error : toast.tone === "success" ? styles.success : null]}
          testID="toast"
        >
          <Text weight="bold">{toast.title}</Text>
          {toast.body ? (
            <Text tone="muted" variant="caption">
              {toast.body}
            </Text>
          ) : null}
        </Pressable>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  host: {
    position: "absolute",
    left: spacing.lg,
    right: spacing.lg,
    alignItems: "center",
    gap: spacing.sm
  },
  card: {
    width: "100%",
    maxWidth: 520,
    padding: spacing.md,
    borderRadius: radii.lg,
    backgroundColor: colors.surfaceSubtle,
    borderWidth: 1,
    borderColor: colors.borderStrong,
    gap: 2,
    ...shadows.floating
  },
  error: {
    backgroundColor: colors.dangerSoft,
    borderColor: colors.dangerBorder
  },
  success: {
    backgroundColor: colors.successSoft,
    borderColor: colors.successBorder
  }
});
