import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../api/client";
import { safetyApi } from "../api/dating";
import { REPORT_REASONS, type ReportReason } from "../api/types";
import { queryKeys } from "../lib/queryClient";
import type { AppScreenProps } from "../navigation/types";
import { showToast } from "../shared/feedback";
import { FormScreen } from "../shared/layout";
import { Button, Input, Notice, Text, colors, radii, spacing } from "../shared/ui";

export default function ReportScreen({ navigation, route }: AppScreenProps<"Report">) {
  const { name, userId } = route.params;
  const queryClient = useQueryClient();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [sending, setSending] = useState(false);

  const submit = async () => {
    if (!reason) {
      setError("Choisissez un motif.");
      return;
    }
    setSending(true);
    setError(null);
    try {
      await safetyApi.report(userId, reason, details.trim());
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      showToast({ title: "Merci pour votre signalement", body: `${name} a été bloqué·e. Notre équipe va examiner la situation.`, tone: "success" });
      navigation.navigate("Tabs");
    } catch (err) {
      setError(errorMessage(err));
      setSending(false);
    }
  };

  return (
    <FormScreen testID="report-screen">
      <Text variant="heading" weight="bold">
        Signaler {name}
      </Text>
      <Text tone="muted">
        Votre signalement est confidentiel. {name} sera automatiquement bloqué·e et nous conserverons les derniers messages échangés
        pour la modération.
      </Text>
      <View style={styles.reasons}>
        {REPORT_REASONS.map((r) => (
          <Pressable
            accessibilityRole="radio"
            accessibilityState={{ selected: reason === r.value }}
            key={r.value}
            onPress={() => setReason(r.value)}
            style={[styles.reason, reason === r.value ? styles.reasonSelected : null]}
            testID={`report-reason-${r.value}`}
          >
            <Ionicons color={reason === r.value ? colors.primary : colors.textMuted} name={reason === r.value ? "radio-button-on" : "radio-button-off"} size={20} />
            <Text>{r.label}</Text>
          </Pressable>
        ))}
      </View>
      <Input helperText={`${details.length}/1000`} label="Détails (facultatif)" maxLength={1000} multiline onChangeText={setDetails} value={details} />
      {error ? <Notice title={error} tone="danger" /> : null}
      <Button fullWidth label="Envoyer le signalement" loading={sending} onPress={submit} size="lg" testID="report-submit" variant="destructive" />
    </FormScreen>
  );
}

const styles = StyleSheet.create({
  reasons: {
    gap: spacing.sm
  },
  reason: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md,
    padding: spacing.md,
    borderRadius: radii.md,
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: colors.surface
  },
  reasonSelected: {
    borderColor: colors.primaryBorder,
    backgroundColor: colors.primarySoft
  }
});
