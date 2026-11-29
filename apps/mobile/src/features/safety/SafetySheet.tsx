import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { errorMessage } from "../../api/client";
import type { ReportReason } from "../../api/types";
import { reportReasonLabels, reportReasons } from "../../lib/labels";
import { useBlock, useReport } from "../../state/matching";
import { useTheme } from "../../theme";
import { ActionSheet, Button, Icon, Sheet, Text, TextField, showToast } from "../../ui";

type Props = {
  userId: string;
  name: string;
  visible: boolean;
  onClose: () => void;
  /** Called after a successful block or report (the person is gone). */
  onDone: () => void;
  extraActions?: { label: string; onPress: () => void; destructive?: boolean; testID?: string }[];
};

/** Menu offering block / report (+ optional actions like unmatch). */
export function SafetySheet({ userId, name, visible, onClose, onDone, extraActions = [] }: Props) {
  const [mode, setMode] = useState<"menu" | "report" | "confirm-block" | null>(null);
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const block = useBlock();
  const report = useReport();
  const { colors, radii } = useTheme();
  const current = visible ? (mode ?? "menu") : null;

  const close = () => {
    setMode(null);
    setReason(null);
    setDetails("");
    onClose();
  };

  async function confirmBlock() {
    try {
      await block.mutateAsync(userId);
      showToast(`${name} est bloqué·e. Vous ne vous verrez plus.`, "success");
      close();
      onDone();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  async function submitReport() {
    if (!reason) return;
    try {
      await report.mutateAsync({ userId, reason, details });
      showToast("Merci. Le signalement est envoyé et cette personne est bloquée.", "success");
      close();
      onDone();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  return (
    <>
      <ActionSheet
        visible={current === "menu"}
        onClose={close}
        closeOnSelect={false}
        title={name}
        actions={[
          ...extraActions.map((a) => ({
            ...a,
            onPress: () => {
              close();
              a.onPress();
            }
          })),
          { label: `Bloquer ${name}`, destructive: true, onPress: () => setMode("confirm-block"), testID: "safety-block" },
          { label: `Signaler ${name}`, destructive: true, onPress: () => setMode("report"), testID: "safety-report" }
        ]}
      />
      <Sheet visible={current === "confirm-block"} onClose={close} title={`Bloquer ${name} ?`}>
        <View style={{ gap: 12 }}>
          <Text tone="muted">
            {name} ne pourra plus voir votre profil ni vous écrire, et votre conversation sera supprimée. {name} ne sera pas
            prévenu·e.
          </Text>
          <Button label="Bloquer" variant="danger" onPress={() => void confirmBlock()} loading={block.isPending} testID="safety-block-confirm" />
          <Button label="Annuler" variant="ghost" onPress={close} />
        </View>
      </Sheet>
      <Sheet visible={current === "report"} onClose={close} title={`Signaler ${name}`}>
        <View style={{ gap: 8 }}>
          <Text tone="muted" variant="caption">
            Votre signalement est confidentiel. La personne sera automatiquement bloquée.
          </Text>
          {reportReasons.map((r) => (
            <Pressable
              key={r}
              accessibilityRole="radio"
              accessibilityState={{ selected: reason === r }}
              onPress={() => setReason(r)}
              testID={`report-reason-${r}`}
              style={[
                styles.reason,
                { borderColor: reason === r ? colors.accent : colors.border, backgroundColor: colors.surface, borderRadius: radii.md }
              ]}
            >
              <Icon name={reason === r ? "radio-button-on" : "radio-button-off"} size={20} color={reason === r ? colors.accent : colors.textSubtle} />
              <Text style={styles.flex}>{reportReasonLabels[r]}</Text>
            </Pressable>
          ))}
          <TextField
            label="Détails (facultatif)"
            value={details}
            onChangeText={setDetails}
            multiline
            maxLength={1000}
            counter
            testID="report-details"
          />
          <Button label="Envoyer le signalement" variant="danger" disabled={!reason} loading={report.isPending} onPress={() => void submitReport()} testID="report-submit" />
        </View>
      </Sheet>
    </>
  );
}

const styles = StyleSheet.create({
  reason: { flexDirection: "row", alignItems: "center", gap: 12, padding: 14, borderWidth: 1.5 },
  flex: { flex: 1 }
});
