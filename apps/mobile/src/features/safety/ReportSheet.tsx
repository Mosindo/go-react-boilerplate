import React, { useState } from "react";
import { Modal, ScrollView, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import type { ReportReason } from "../../api/types";
import { radii, spacing, useTheme } from "../../theme";
import { Button, Text, TextField, showToast } from "../../ui";
import { reportReasons } from "../../utils/labels";
import { OptionRow } from "../profile/ProfileFields";

type Props = {
  userId: string | null;
  firstName: string;
  onClose: () => void;
  onReported: () => void;
};

export function ReportSheet({ userId, firstName, onClose, onReported }: Props) {
  const { colors } = useTheme();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (!userId || !reason) {
      return;
    }
    setLoading(true);
    try {
      await safetyApi.report(userId, reason, details);
      showToast(`Merci. ${firstName} a été signalé·e et bloqué·e.`, "success");
      setReason(null);
      setDetails("");
      onReported();
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal visible={!!userId} transparent animationType="slide" onRequestClose={onClose}>
      <View style={[styles.backdrop, { backgroundColor: colors.overlay }]}>
        <View style={[styles.sheet, { backgroundColor: colors.surface, borderColor: colors.border }]}>
          <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
            <Text variant="heading" accessibilityRole="header">
              Signaler {firstName}
            </Text>
            <Text tone="muted" variant="caption">
              Votre signalement est confidentiel. La personne sera aussi bloquée : vous ne vous verrez plus.
            </Text>
            <View style={styles.options}>
              {reportReasons.map((r) => (
                <OptionRow
                  key={r.value}
                  testID={`report-${r.value}`}
                  label={r.label}
                  selected={reason === r.value}
                  onPress={() => setReason(r.value)}
                />
              ))}
            </View>
            <TextField
              label="Précisions (facultatif)"
              value={details}
              onChangeText={setDetails}
              multiline
              maxLength={1000}
              counter
            />
            <Button
              testID="report-submit"
              label="Envoyer le signalement"
              variant="danger"
              onPress={submit}
              loading={loading}
              disabled={!reason}
            />
            <Button label="Annuler" variant="ghost" onPress={onClose} />
          </ScrollView>
        </View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, justifyContent: "flex-end" },
  sheet: {
    maxHeight: "90%",
    borderTopLeftRadius: radii.xl,
    borderTopRightRadius: radii.xl,
    borderWidth: 1,
    width: "100%",
    maxWidth: 640,
    alignSelf: "center"
  },
  content: { padding: spacing.lg, gap: spacing.md },
  options: { gap: spacing.xs }
});
