import React, { useState } from "react";
import { Modal, ScrollView, StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../api/client";
import { safetyApi } from "../api/safety";
import type { ReportReason } from "../api/types";
import { queryKeys } from "../state/queryClient";
import { Button, ChoiceList, Text, TextField, colors, layout, radii, showToast, spacing } from "../ui";

const reasons: { value: ReportReason; label: string }[] = [
  { value: "fake_profile", label: "Faux profil ou usurpation" },
  { value: "inappropriate_content", label: "Contenu inapproprié" },
  { value: "harassment", label: "Harcèlement ou propos offensants" },
  { value: "spam", label: "Spam ou arnaque" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre" }
];

type ReportSheetProps = {
  visible: boolean;
  userId: string;
  firstName: string;
  onClose: () => void;
  onDone: () => void;
};

/** Report form. Reporting also blocks the person (server-side). */
export function ReportSheet({ visible, userId, firstName, onClose, onDone }: ReportSheetProps) {
  const client = useQueryClient();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    if (!reason) return;
    setBusy(true);
    try {
      await safetyApi.report(userId, reason, details.trim());
      showToast(`Merci. ${firstName} a été signalé·e et bloqué·e.`, "success");
      void client.invalidateQueries({ queryKey: queryKeys.matches });
      void client.invalidateQueries({ queryKey: queryKeys.blocks });
      setReason(null);
      setDetails("");
      onDone();
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal visible={visible} animationType="slide" transparent onRequestClose={onClose}>
      <View style={styles.backdrop}>
        <View style={styles.sheet}>
          <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
            <Text variant="heading">Signaler {firstName}</Text>
            <Text tone="muted">Votre signalement est confidentiel. La personne sera aussi bloquée : vous ne vous verrez plus.</Text>
            <ChoiceList options={reasons} selected={reason ? [reason] : []} onToggle={setReason} testIDPrefix="report-reason" />
            <TextField label="Précisions (facultatif)" value={details} onChangeText={setDetails} multiline maxLength={1000} counter />
            <Button label="Envoyer le signalement" onPress={submit} disabled={!reason} loading={busy} testID="report-submit" />
            <Button label="Annuler" variant="ghost" onPress={onClose} />
          </ScrollView>
        </View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, backgroundColor: colors.scrim, justifyContent: "flex-end" },
  sheet: {
    maxHeight: "90%",
    backgroundColor: colors.backgroundElevated,
    borderTopLeftRadius: radii.xl,
    borderTopRightRadius: radii.xl,
    width: "100%",
    maxWidth: layout.maxContentWidth,
    alignSelf: "center"
  },
  content: { padding: spacing.lg, gap: spacing.md }
});
