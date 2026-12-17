import { useQueryClient } from "@tanstack/react-query";
import React, { useState } from "react";
import { errorMessage } from "../api/client";
import { safetyApi } from "../api/endpoints";
import { ReportSheet } from "../features/safety/ReportSheet";
import { toast, useConfirm } from "../ui";
import { keys } from "./queries";

/** Block and report flows shared by profile and conversation screens. */
export function useSafety(onDone?: () => void) {
  const queryClient = useQueryClient();
  const [dialog, confirm] = useConfirm();
  const [reportTarget, setReportTarget] = useState<{ id: string; name: string } | null>(null);

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: keys.conversations });
    void queryClient.invalidateQueries({ queryKey: keys.notifications });
    void queryClient.invalidateQueries({ queryKey: keys.blocks });
  };

  const block = async (userId: string, name: string) => {
    const ok = await confirm({
      title: `Bloquer ${name} ?`,
      message: "Vous ne vous verrez plus et votre conversation sera supprimée. Cette personne n'est pas prévenue.",
      confirmLabel: "Bloquer",
      destructive: true
    });
    if (!ok) return;
    try {
      await safetyApi.block(userId);
      refresh();
      toast(`${name} a été bloqué·e.`, "success");
      onDone?.();
    } catch (error) {
      toast(errorMessage(error), "error");
    }
  };

  const element = (
    <>
      {dialog}
      <ReportSheet
        target={reportTarget}
        onClose={() => setReportTarget(null)}
        onReported={() => {
          refresh();
          onDone?.();
        }}
      />
    </>
  );

  return { element, block, report: (userId: string, name: string) => setReportTarget({ id: userId, name }) };
}
