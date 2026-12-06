import { useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { discoveryApi, safetyApi } from "../../api/endpoints";
import { keys } from "../../hooks/queries";
import { confirm, showToast } from "../../ui";

/** Block / report / unmatch flows shared by the profile and chat screens. */
export function useSafetyActions(target: { userId: string; firstName: string }, onDone: () => void) {
  const client = useQueryClient();
  const [reportOpen, setReportOpen] = useState(false);

  const refreshAll = () => {
    void client.invalidateQueries({ queryKey: keys.conversations });
    void client.invalidateQueries({ queryKey: keys.deck });
    void client.invalidateQueries({ queryKey: keys.blocked });
  };

  const block = async () => {
    const ok = await confirm({
      title: `Bloquer ${target.firstName} ?`,
      message: "Vous ne vous verrez plus, nulle part. Votre match et votre conversation seront supprimés.",
      confirmLabel: "Bloquer",
      destructive: true
    });
    if (!ok) {
      return;
    }
    try {
      await safetyApi.block(target.userId);
      showToast(`${target.firstName} est bloqué·e.`, "success");
      refreshAll();
      onDone();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  const unmatch = async (matchId: string) => {
    const ok = await confirm({
      title: `Annuler le match avec ${target.firstName} ?`,
      message: "La conversation sera supprimée pour vous deux. Cette action est définitive.",
      confirmLabel: "Annuler le match",
      destructive: true
    });
    if (!ok) {
      return;
    }
    try {
      await discoveryApi.unmatch(matchId);
      refreshAll();
      onDone();
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  };

  return {
    block,
    unmatch,
    reportOpen,
    openReport: () => setReportOpen(true),
    closeReport: () => setReportOpen(false),
    onReported: () => {
      setReportOpen(false);
      refreshAll();
      onDone();
    }
  };
}
