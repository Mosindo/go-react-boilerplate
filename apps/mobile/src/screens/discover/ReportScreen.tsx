import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { safetyApi } from "../../api/social";
import { errorMessage } from "../../api/errors";
import type { ReportReason } from "../../api/types";
import { keys } from "../../hooks/queries";
import type { MainScreenProps } from "../../navigation/types";
import { spacing } from "../../theme";
import { Button, Chip, Header, Input, Screen, Text, showToast } from "../../ui";

const reasons: { value: ReportReason; label: string }[] = [
  { value: "fake_profile", label: "Faux profil" },
  { value: "inappropriate_content", label: "Contenu inapproprié" },
  { value: "harassment", label: "Harcèlement" },
  { value: "spam", label: "Spam ou arnaque" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre" }
];

export default function ReportScreen({ navigation, route }: MainScreenProps<"Report">) {
  const { userId, firstName } = route.params;
  const client = useQueryClient();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    if (!reason) return;
    setBusy(true);
    try {
      await safetyApi.report(userId, reason, details);
      showToast("Merci. Signalement envoyé et profil bloqué.", "success");
      void client.invalidateQueries({ queryKey: keys.matches });
      void client.invalidateQueries({ queryKey: keys.discovery });
      void client.invalidateQueries({ queryKey: keys.blocks });
      navigation.popToTop();
    } catch (e) {
      showToast(errorMessage(e), "error");
      setBusy(false);
    }
  };

  return (
    <Screen
      scroll
      edges={["top", "left", "right", "bottom"]}
      header={<Header onBack={navigation.goBack} title="Signaler" />}
      footer={
        <Button
          label="Envoyer le signalement"
          testID="report-submit"
          disabled={!reason}
          loading={busy}
          onPress={submit}
        />
      }
    >
      <View style={styles.body}>
        <Text variant="title">Que se passe-t-il avec {firstName} ?</Text>
        <Text tone="muted">
          Votre signalement est confidentiel. {firstName} sera aussi bloqué·e pour vous protéger immédiatement.
        </Text>
        <View style={styles.chips}>
          {reasons.map((r) => (
            <Chip key={r.value} label={r.label} selected={reason === r.value} onPress={() => setReason(r.value)} />
          ))}
        </View>
        <Input
          label="Détails (facultatif)"
          value={details}
          onChangeText={setDetails}
          multiline
          maxLength={1000}
          showCount
        />
        <Text variant="caption" tone="subtle">
          En cas de danger immédiat, contactez les services d&apos;urgence (112).
        </Text>
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: { gap: spacing.md },
  chips: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
