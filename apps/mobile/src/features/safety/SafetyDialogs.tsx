import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { queryKeys } from "../../api/queryKeys";
import { blockUser, reportUser } from "../../api/safety";
import type { ReportReason } from "../../api/types";
import { reportReasons } from "../../lib/labels";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Dialog, Text, TextField, showToast } from "../../ui";

type Props = {
  userId: string;
  firstName: string;
  mode: "report" | "block" | null;
  onClose: () => void;
  onDone: () => void;
};

/** Report (which also blocks) and block confirmation dialogs. */
export function SafetyDialogs({ userId, firstName, mode, onClose, onDone }: Props) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const queryClient = useQueryClient();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
    void queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
  };

  const submitReport = async () => {
    if (!reason) return;
    try {
      await reportUser(userId, reason, details);
      showToast("Merci. Votre signalement a été transmis et ce profil est bloqué.", "success");
      refresh();
      onDone();
    } catch (err) {
      showToast(errorMessage(err), "error");
    }
  };

  const submitBlock = async () => {
    try {
      await blockUser(userId);
      showToast(`${firstName} est bloqué·e. Vous ne vous verrez plus.`, "success");
      refresh();
      onDone();
    } catch (err) {
      showToast(errorMessage(err), "error");
    }
  };

  return (
    <>
      <Dialog
        confirmDisabled={!reason}
        confirmLabel="Signaler"
        destructive
        message="Votre signalement est confidentiel. Le profil sera aussi bloqué pour vous protéger."
        onCancel={onClose}
        onConfirm={submitReport}
        testID="report-dialog"
        title={`Signaler ${firstName}`}
        visible={mode === "report"}
      >
        <View style={styles.reasons}>
          {reportReasons.map((r) => (
            <Pressable
              accessibilityRole="radio"
              accessibilityState={{ selected: reason === r.value }}
              key={r.value}
              onPress={() => setReason(r.value)}
              style={styles.reason}
              testID={`report-reason-${r.value}`}
            >
              <Ionicons
                color={reason === r.value ? theme.colors.primary : theme.colors.textSubtle}
                name={reason === r.value ? "radio-button-on" : "radio-button-off"}
                size={20}
              />
              <Text style={styles.flex}>{r.label}</Text>
            </Pressable>
          ))}
        </View>
        <TextField
          counter
          maxLength={1000}
          multiline
          onChangeText={setDetails}
          placeholder="Détails (facultatif)"
          value={details}
        />
      </Dialog>
      <Dialog
        confirmLabel="Bloquer"
        destructive
        message={`${firstName} ne pourra plus voir votre profil ni vous écrire, et votre conversation sera supprimée. ${firstName} ne sera pas prévenu·e.`}
        onCancel={onClose}
        onConfirm={submitBlock}
        testID="block-dialog"
        title={`Bloquer ${firstName} ?`}
        visible={mode === "block"}
      />
    </>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    reasons: { gap: 2 },
    reason: { flexDirection: "row", alignItems: "center", gap: t.spacing.xs, minHeight: 40 },
    flex: { flex: 1 }
  });
