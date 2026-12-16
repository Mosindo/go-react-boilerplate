import React, { useState } from "react";
import { Pressable, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import type { ReportReason } from "../../api/types";
import { reportReasonLabels, reportReasons } from "../../lib/labels";
import { queryClient, queryKeys } from "../../state/queryClient";
import { useTheme } from "../../theme";
import { Dialog, Text, TextField, showToast } from "../../ui";

function afterSafetyAction() {
  void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
  void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
  void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
}

type Props = { userId: string; firstName: string; visible: boolean; onClose: () => void; onDone: () => void };

export function BlockDialog({ userId, firstName, visible, onClose, onDone }: Props) {
  const [loading, setLoading] = useState(false);
  return (
    <Dialog
      confirmLabel={`Bloquer ${firstName}`}
      destructive
      loading={loading}
      message={`${firstName} ne pourra plus vous voir ni vous écrire, et votre conversation sera supprimée. ${firstName} ne sera pas prévenu·e.`}
      onCancel={onClose}
      onConfirm={async () => {
        setLoading(true);
        try {
          await safetyApi.block(userId);
          afterSafetyAction();
          showToast(`${firstName} a été bloqué·e.`, "success");
          onDone();
        } catch (e) {
          showToast(errorMessage(e), "error");
        } finally {
          setLoading(false);
        }
      }}
      title="Bloquer ce profil ?"
      visible={visible}
    />
  );
}

export function ReportDialog({ userId, firstName, visible, onClose, onDone }: Props) {
  const { colors, spacing } = useTheme();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const [loading, setLoading] = useState(false);
  return (
    <Dialog
      confirmLabel="Envoyer le signalement"
      destructive
      loading={loading}
      message={`Votre signalement est confidentiel. ${firstName} sera aussi bloqué·e pour vous protéger.`}
      onCancel={onClose}
      onConfirm={async () => {
        if (!reason) {
          showToast("Choisissez un motif.", "error");
          return;
        }
        setLoading(true);
        try {
          await safetyApi.report(userId, reason, details.trim());
          afterSafetyAction();
          showToast("Merci, votre signalement a été transmis.", "success");
          onDone();
        } catch (e) {
          showToast(errorMessage(e), "error");
        } finally {
          setLoading(false);
        }
      }}
      title={`Signaler ${firstName}`}
      visible={visible}
    >
      <View accessibilityRole="radiogroup" style={{ gap: 2 }}>
        {reportReasons.map((r) => (
          <Pressable
            accessibilityRole="radio"
            accessibilityState={{ checked: reason === r }}
            key={r}
            onPress={() => setReason(r)}
            style={{ flexDirection: "row", alignItems: "center", gap: spacing.xs, paddingVertical: 8 }}
          >
            <Ionicons color={reason === r ? colors.primary : colors.textSubtle} name={reason === r ? "radio-button-on" : "radio-button-off"} size={20} />
            <Text>{reportReasonLabels[r]}</Text>
          </Pressable>
        ))}
      </View>
      <TextField counter label="Détails (facultatif)" maxLength={1000} multiline onChangeText={setDetails} value={details} />
    </Dialog>
  );
}
