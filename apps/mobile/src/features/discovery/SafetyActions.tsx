import React, { useState } from "react";
import { View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queries";
import type { ProfileCard, ReportReason } from "../../api/types";
import { Chip, ChipGroup, Dialog, InlineError, TextField, useToast } from "../../components";

const REASONS: { value: ReportReason; label: string }[] = [
  { value: "fake_profile", label: "Faux profil" },
  { value: "inappropriate_content", label: "Contenu inapproprié" },
  { value: "harassment", label: "Harcèlement" },
  { value: "spam", label: "Spam / arnaque" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre" }
];

type Mode = "block" | "report" | null;

/** Block / report dialogs shared by the profile and chat screens. */
export function useSafetyActions(target: { userId: string; firstName: string } | null, onDone: () => void) {
  const toast = useToast();
  const queryClient = useQueryClient();
  const [mode, setMode] = useState<Mode>(null);
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const close = () => {
    setMode(null);
    setReason(null);
    setDetails("");
    setError(null);
  };

  const afterSafetyAction = () => {
    if (!target) return;
    queryClient.setQueryData<ProfileCard[]>(queryKeys.discovery, (cards) => cards?.filter((c) => c.userId !== target.userId));
    void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    void queryClient.invalidateQueries({ queryKey: queryKeys.blocked });
  };

  const confirm = async () => {
    if (!target) return;
    if (mode === "report" && !reason) {
      setError("Choisissez un motif.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      if (mode === "block") {
        await safetyApi.block(target.userId);
        toast(`${target.firstName} est bloqué·e`, "success");
      } else if (mode === "report" && reason) {
        await safetyApi.report(target.userId, reason, details.trim());
        toast("Merci. Le signalement a été envoyé et la personne bloquée.", "success");
      }
      afterSafetyAction();
      close();
      onDone();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  };

  const dialog = (
    <Dialog
      visible={mode !== null}
      title={mode === "block" ? `Bloquer ${target?.firstName ?? ""} ?` : `Signaler ${target?.firstName ?? ""}`}
      message={
        mode === "block"
          ? "Vous ne vous verrez plus, et votre conversation éventuelle sera supprimée. Cette personne n'est pas prévenue."
          : "Votre signalement est confidentiel. La personne sera aussi bloquée pour vous."
      }
      confirmLabel={mode === "block" ? "Bloquer" : "Envoyer le signalement"}
      destructive
      loading={busy}
      onConfirm={confirm}
      onCancel={close}
    >
      {mode === "report" ? (
        <View>
          <InlineError message={error} />
          <ChipGroup>
            {REASONS.map((r) => (
              <Chip
                key={r.value}
                label={r.label}
                selected={reason === r.value}
                onPress={() => setReason(r.value)}
                testID={`report-${r.value}`}
              />
            ))}
          </ChipGroup>
          <TextField label="Détails (facultatif)" value={details} onChangeText={setDetails} multiline maxLengthCounter={1000} />
        </View>
      ) : (
        <InlineError message={error} />
      )}
    </Dialog>
  );

  return { openBlock: () => setMode("block"), openReport: () => setMode("report"), dialog };
}
