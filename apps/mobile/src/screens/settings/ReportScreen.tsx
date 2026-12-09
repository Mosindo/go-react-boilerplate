import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import type { ReportReason } from "../../api/types";
import type { AppScreenProps } from "../../navigation/types";
import { queryClient, queryKeys } from "../../state/queryClient";
import { spacing } from "../../theme";
import { Button, Chip, Screen, Text, TextField, showToast } from "../../ui";

const REASONS: [ReportReason, string][] = [
  ["fake_profile", "Faux profil"],
  ["inappropriate_content", "Contenu inapproprié"],
  ["harassment", "Harcèlement ou menaces"],
  ["spam", "Spam ou arnaque"],
  ["underage", "Personne mineure"],
  ["other", "Autre"]
];

export default function ReportScreen({ route, navigation }: AppScreenProps<"Report">) {
  const { userId, firstName } = route.params;
  const [reason, setReason] = useState<ReportReason | null>(route.params.reason ?? null);
  const [details, setDetails] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [sending, setSending] = useState(false);

  async function submit() {
    if (!reason) {
      setError("Choisissez un motif.");
      return;
    }
    setSending(true);
    try {
      await safetyApi.report(userId, reason, details);
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
      showToast(`Merci. ${firstName} a été signalé·e et bloqué·e.`, "success");
      navigation.popToTop();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setSending(false);
    }
  }

  return (
    <Screen
      footer={
        <Button label="Envoyer le signalement" loading={sending} onPress={submit} testID="report-submit" variant="danger" />
      }
      scroll
    >
      <Text variant="title">Signaler {firstName}</Text>
      <Text tone="muted">
        Votre signalement est confidentiel. {firstName} sera aussi bloqué·e : vous ne vous verrez plus et la conversation sera
        fermée. En cas de danger immédiat, contactez le 17 (ou le 112).
      </Text>
      <View style={styles.chips}>
        {REASONS.map(([value, label]) => (
          <Chip
            key={value}
            label={label}
            onPress={() => setReason(value)}
            selected={reason === value}
            testID={`report-reason-${value}`}
          />
        ))}
      </View>
      <TextField
        hint={`${details.length}/1000`}
        label="Détails (facultatif)"
        maxLength={1000}
        multiline
        onChangeText={setDetails}
        value={details}
      />
      {error ? <Text tone="danger">{error}</Text> : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
