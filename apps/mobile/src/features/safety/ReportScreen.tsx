import { Ionicons } from "@expo/vector-icons";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/lueur";
import type { PublicProfile, ReportReason } from "../../api/types";
import { REPORT_REASONS } from "../../lib/format";
import type { AppScreenProps } from "../../navigation/types";
import { keys } from "../../state/queryClient";
import { radii, spacing, useTheme } from "../../theme";
import { Button, Header, Screen, Text, TextField, showToast } from "../../ui";

export function ReportScreen({ navigation, route }: AppScreenProps<"Report">) {
  const { userId, firstName } = route.params;
  const { colors } = useTheme();
  const qc = useQueryClient();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");

  const mutation = useMutation({
    mutationFn: () => safetyApi.report(userId, reason as ReportReason, details),
    onSuccess: () => {
      qc.setQueryData<PublicProfile[]>(keys.discovery, (list) => list?.filter((p) => p.userId !== userId));
      void qc.invalidateQueries({ queryKey: keys.conversations });
      void qc.invalidateQueries({ queryKey: keys.likes });
      void qc.invalidateQueries({ queryKey: keys.blocks });
      showToast(`Merci. ${firstName} a été signalé·e et bloqué·e.`, "success");
      navigation.popToTop();
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  return (
    <Screen
      scroll
      testID="report-screen"
      footer={
        <Button
          label="Signaler et bloquer"
          variant="primary"
          disabled={!reason}
          loading={mutation.isPending}
          onPress={() => mutation.mutate()}
          testID="report-submit"
        />
      }
    >
      <Header
        title={`Signaler ${firstName}`}
        subtitle="Votre signalement est confidentiel. Ce membre sera aussi bloqué : vous ne vous verrez plus."
        onBack={navigation.goBack}
      />
      <View style={styles.reasons} accessibilityRole="radiogroup">
        {REPORT_REASONS.map((r) => {
          const selected = r.value === reason;
          return (
            <Pressable
              key={r.value}
              accessibilityRole="radio"
              accessibilityState={{ checked: selected }}
              onPress={() => setReason(r.value)}
              style={[styles.reason, { borderColor: selected ? colors.primary : colors.border, backgroundColor: colors.surface }]}
              testID={`report-reason-${r.value}`}
            >
              <Ionicons name={selected ? "radio-button-on" : "radio-button-off"} size={22} color={selected ? colors.primary : colors.textMuted} />
              <Text>{r.label}</Text>
            </Pressable>
          );
        })}
      </View>
      <TextField
        label="Précisions (facultatif)"
        value={details}
        onChangeText={setDetails}
        multiline
        maxLength={1000}
        placeholder="Décrivez ce qui s'est passé"
      />
      <Text variant="caption" tone="subtle" style={styles.note}>
        En cas de danger immédiat, contactez le 17 (police) ou le 112.
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  reasons: { gap: spacing.xs, marginVertical: spacing.md },
  reason: { flexDirection: "row", alignItems: "center", gap: spacing.sm, padding: spacing.md, borderRadius: radii.md, borderWidth: 1.5 },
  note: { marginTop: spacing.md }
});
