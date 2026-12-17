import React, { useState } from "react";
import { Modal, Pressable, ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import type { ReportReason } from "../../api/types";
import { REPORT_REASONS, reportReasonLabels } from "../../lib/labels";
import { useTheme } from "../../theme/ThemeProvider";
import { Button, Chip, Text, TextField, toast } from "../../ui";

type Props = {
  target: { id: string; name: string } | null;
  onClose: () => void;
  onReported: () => void;
};

export function ReportSheet({ target, onClose, onReported }: Props) {
  const { colors, radii, spacing } = useTheme();
  const insets = useSafeAreaInsets();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const [busy, setBusy] = useState(false);

  const close = () => {
    setReason(null);
    setDetails("");
    onClose();
  };

  const submit = async () => {
    if (!target || !reason) return;
    setBusy(true);
    try {
      await safetyApi.report(target.id, reason, details.trim());
      toast("Merci. Le signalement est envoyé et ce profil est bloqué.", "success");
      close();
      onReported();
    } catch (error) {
      toast(errorMessage(error), "error");
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal visible={target !== null} transparent animationType="slide" onRequestClose={close}>
      <Pressable style={{ flex: 1, backgroundColor: colors.overlay, justifyContent: "flex-end" }} onPress={close}>
        <Pressable
          onPress={() => undefined}
          style={{ maxHeight: "90%", backgroundColor: colors.elevated, borderTopLeftRadius: radii.xl, borderTopRightRadius: radii.xl }}
        >
          <ScrollView
            contentContainerStyle={{ padding: spacing.xl, paddingBottom: spacing.xl + insets.bottom, gap: spacing.md }}
            keyboardShouldPersistTaps="handled"
          >
            <Text variant="heading">Signaler {target?.name}</Text>
            <Text tone="muted">Ton signalement est confidentiel. La personne sera aussi bloquée pour toi.</Text>
            <View style={{ flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }}>
              {REPORT_REASONS.map((r) => (
                <Chip key={r} label={reportReasonLabels[r]} selected={reason === r} onPress={() => setReason(r)} />
              ))}
            </View>
            <TextField
              label="Détails (facultatif)"
              value={details}
              onChangeText={setDetails}
              multiline
              maxLength={1000}
              counter
              placeholder="Ce qui s'est passé…"
            />
            <Button label="Envoyer le signalement" variant="danger" disabled={!reason} loading={busy} onPress={submit} />
            <Button label="Annuler" variant="ghost" onPress={close} />
          </ScrollView>
        </Pressable>
      </Pressable>
    </Modal>
  );
}
