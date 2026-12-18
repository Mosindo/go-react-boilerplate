import React, { useState } from "react";
import { Modal, ScrollView, StyleSheet, View } from "react-native";
import { useMutation } from "@tanstack/react-query";
import { reportUser } from "../api/safety";
import type { ReportReason } from "../api/types";
import { showToast } from "../shared/feedback";
import { Button, Chip, Input, Text, colors, radii, spacing } from "../shared/ui";
import { reportReasonLabels } from "../utils/format";

type Props = {
  visible: boolean;
  userId: string;
  firstName: string;
  onClose: () => void;
  onReported: () => void;
};

const REASONS = Object.keys(reportReasonLabels) as ReportReason[];

export function ReportDialog({ visible, userId, firstName, onClose, onReported }: Props) {
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const mutation = useMutation({
    mutationFn: () => reportUser(userId, reason ?? "other", details),
    onSuccess: () => {
      showToast(`Merci. ${firstName} a été signalé·e et bloqué·e.`, "success");
      setReason(null);
      setDetails("");
      onReported();
    },
    onError: (err: Error) => showToast(err.message, "danger")
  });

  return (
    <Modal animationType="slide" onRequestClose={onClose} transparent visible={visible}>
      <View style={styles.backdrop}>
        <View accessibilityViewIsModal style={styles.sheet} testID="report-dialog">
          <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
            <Text variant="title">Signaler {firstName}</Text>
            <Text tone="muted">
              Votre signalement est confidentiel. {firstName} sera aussi bloqué·e : vous ne vous verrez plus.
            </Text>
            <View style={styles.reasons}>
              {REASONS.map((r) => (
                <Chip
                  key={r}
                  label={reportReasonLabels[r]}
                  onPress={() => setReason(r)}
                  selected={reason === r}
                  testID={`report-reason-${r}`}
                />
              ))}
            </View>
            <Input
              label="Détails (facultatif)"
              maxLength={1000}
              multiline
              onChangeText={setDetails}
              placeholder="Décrivez ce qui s'est passé"
              value={details}
            />
            <Button
              disabled={!reason}
              label="Envoyer le signalement"
              loading={mutation.isPending}
              onPress={() => mutation.mutate()}
              testID="report-submit"
              variant="danger"
            />
            <Button label="Annuler" onPress={onClose} variant="ghost" />
          </ScrollView>
        </View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: {
    flex: 1,
    backgroundColor: colors.overlay,
    justifyContent: "flex-end",
    alignItems: "center"
  },
  sheet: {
    width: "100%",
    maxWidth: 560,
    maxHeight: "90%",
    backgroundColor: colors.backgroundElevated,
    borderTopLeftRadius: radii.xl,
    borderTopRightRadius: radii.xl
  },
  content: {
    padding: spacing.xl,
    gap: spacing.lg
  },
  reasons: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: spacing.sm
  }
});
