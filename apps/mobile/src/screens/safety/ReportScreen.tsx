import React, { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import { REPORT_REASONS, type ReportReason } from "../../api/types";
import { ChoiceGroup } from "../../components/ChoiceGroup";
import { queryKeys } from "../../hooks/queryClient";
import type { RootScreenProps } from "../../navigation/types";
import { emitDeckDecision } from "../discover/deckEvents";
import { Button, Screen, Text, TextField, showToast } from "../../ui";

export default function ReportScreen({ navigation, route }: RootScreenProps<"Report">) {
  const { userId, firstName } = route.params;
  const client = useQueryClient();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (!reason) {
      showToast("Choisissez un motif.", "error");
      return;
    }
    setLoading(true);
    try {
      await safetyApi.report(userId, reason, details.trim());
      emitDeckDecision({ userId, action: "remove" });
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
      void client.invalidateQueries({ queryKey: queryKeys.blocks });
      showToast("Merci. Le signalement a été transmis et ce profil est bloqué.", "success");
      navigation.popToTop();
    } catch (e) {
      showToast(errorMessage(e), "error");
      setLoading(false);
    }
  };

  return (
    <Screen title={`Signaler ${firstName}`} onBack={() => navigation.goBack()} scroll testID="report-screen">
      <Text tone="muted">
        Votre signalement est confidentiel. {firstName} sera aussi bloqué·e : vous ne vous verrez plus.
      </Text>
      <ChoiceGroup
        label="Motif"
        options={REPORT_REASONS}
        selected={reason ? [reason] : []}
        onToggle={(value) => setReason(value)}
        testIDPrefix="report-reason"
      />
      <TextField
        label="Détails (facultatif)"
        value={details}
        onChangeText={setDetails}
        multiline
        maxLength={1000}
        counter
        placeholder="Ce qui s'est passé…"
        testID="report-details"
      />
      <Button
        label="Envoyer le signalement"
        variant="danger"
        onPress={submit}
        loading={loading}
        testID="report-submit"
      />
      <Text variant="caption" tone="subtle">
        En cas de danger immédiat, contactez les services d’urgence (112).
      </Text>
    </Screen>
  );
}
