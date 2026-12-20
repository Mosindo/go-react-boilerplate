import React, { useState } from "react";
import { View } from "react-native";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../api/client";
import { blockUser, reportUser } from "../api/safety";
import type { ReportReason } from "../api/types";
import { queryKeys } from "../hooks/queryClient";
import { Chip, ChipGroup, Dialog, TextField, showToast } from "../ui";
import { REPORT_REASONS } from "../utils/format";

export type SafetyMode = "report" | "block" | null;

type Props = {
  userId: string;
  firstName: string;
  mode: SafetyMode;
  onClose: () => void;
  /** Called after a successful block or report (both hide the person). */
  onDone: () => void;
};

function useInvalidateAfterSafety() {
  const client = useQueryClient();
  return () => {
    void client.invalidateQueries({ queryKey: queryKeys.discovery });
    void client.invalidateQueries({ queryKey: queryKeys.likes });
    void client.invalidateQueries({ queryKey: queryKeys.conversations });
    void client.invalidateQueries({ queryKey: queryKeys.blocks });
    void client.invalidateQueries({ queryKey: queryKeys.badges });
  };
}

export function SafetyDialogs({ userId, firstName, mode, onClose, onDone }: Props) {
  const invalidate = useInvalidateAfterSafety();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");

  const block = useMutation({
    mutationFn: () => blockUser(userId),
    onSuccess: () => {
      invalidate();
      showToast(`${firstName} est bloqué·e`, "success");
      onClose();
      onDone();
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const report = useMutation({
    mutationFn: () => reportUser(userId, reason ?? "other", details),
    onSuccess: () => {
      invalidate();
      showToast("Merci. Notre équipe va examiner ce signalement.", "success");
      setReason(null);
      setDetails("");
      onClose();
      onDone();
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  return (
    <>
      <Dialog
        confirmLabel="Bloquer"
        confirmLoading={block.isPending}
        confirmVariant="danger"
        message={`${firstName} ne pourra plus voir votre profil ni vous écrire. Votre match et votre conversation seront supprimés. Vous pourrez débloquer depuis Confidentialité.`}
        onClose={onClose}
        onConfirm={() => block.mutate()}
        testID="block-dialog"
        title={`Bloquer ${firstName} ?`}
        visible={mode === "block"}
      />
      <Dialog
        confirmDisabled={!reason}
        confirmLabel="Envoyer le signalement"
        confirmLoading={report.isPending}
        confirmVariant="danger"
        message={`Le signalement est anonyme. ${firstName} sera aussi bloqué·e.`}
        onClose={onClose}
        onConfirm={() => report.mutate()}
        testID="report-dialog"
        title={`Signaler ${firstName}`}
        visible={mode === "report"}
      >
        <View style={{ gap: 12 }}>
          <ChipGroup>
            {REPORT_REASONS.map((option) => (
              <Chip
                key={option.value}
                label={option.label}
                onPress={() => setReason(option.value)}
                selected={reason === option.value}
                testID={`report-reason-${option.value}`}
              />
            ))}
          </ChipGroup>
          <TextField
            hint={`${details.length}/1000`}
            label="Détails (facultatif)"
            maxLength={1000}
            multiline
            onChangeText={setDetails}
            placeholder="Ce qui s'est passé…"
            value={details}
          />
        </View>
      </Dialog>
    </>
  );
}
