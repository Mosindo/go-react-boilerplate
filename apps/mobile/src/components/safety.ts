import { errorMessage } from "../api/client";
import { discoveryApi, safetyApi } from "../api/endpoints";
import type { ReportReason } from "../api/types";
import { keys, queryClient } from "../hooks/queryClient";
import { emitDeckEvent } from "../screens/discover/deckEvents";
import { confirm, openDialog, showToast } from "../ui";
import { reportReasonLabels } from "../utils/format";

type Target = { userId: string; firstName: string; matchId?: string | null };

function refreshAfterSafetyAction(userId: string) {
  emitDeckEvent({ type: "removed", userId });
  void queryClient.invalidateQueries({ queryKey: keys.conversations });
  void queryClient.invalidateQueries({ queryKey: keys.likes });
  void queryClient.invalidateQueries({ queryKey: keys.blocks });
  void queryClient.invalidateQueries({ queryKey: keys.endedMatches });
}

/** Asks why, then reports and blocks a member. Resolves to true when the report was sent. */
export async function reportMember(target: Pick<Target, "userId">): Promise<boolean> {
  const reason = await openDialog(
    "Pourquoi signalez-vous ce profil ?",
    "Votre signalement est confidentiel. La personne sera aussi bloquée. Un modérateur pourra lire vos échanges avec elle.",
    [
      ...(Object.keys(reportReasonLabels) as ReportReason[]).map((r) => ({ label: reportReasonLabels[r], value: r })),
      { label: "Annuler", value: "cancel", variant: "ghost" as const }
    ]
  );
  if (!reason || reason === "cancel") {
    return false;
  }
  try {
    await safetyApi.report(target.userId, reason as ReportReason, "");
  } catch (e) {
    showToast(errorMessage(e), "error");
    return false;
  }
  showToast("Merci, votre signalement a été envoyé.", "success");
  refreshAfterSafetyAction(target.userId);
  return true;
}

/**
 * Opens the safety menu for a member. Resolves to true when the member is no
 * longer reachable (unmatched, blocked or reported) so the caller can leave
 * the screen.
 */
export async function openSafetyMenu(target: Target): Promise<boolean> {
  const choice = await openDialog(target.firstName, "Que souhaitez-vous faire ?", [
    ...(target.matchId ? [{ label: "Annuler le match", value: "unmatch" }] : []),
    { label: `Bloquer ${target.firstName}`, value: "block" },
    { label: `Signaler ${target.firstName}`, value: "report", variant: "danger" as const },
    { label: "Annuler", value: "cancel", variant: "ghost" as const }
  ]);

  try {
    if (choice === "unmatch" && target.matchId) {
      if (!(await confirm("Annuler le match ?", "La conversation sera fermée pour vous deux.", "Annuler le match", true))) {
        return false;
      }
      await discoveryApi.unmatch(target.matchId);
      showToast("Match annulé.");
      refreshAfterSafetyAction(target.userId);
      return true;
    }
    if (choice === "block") {
      if (
        !(await confirm(
          `Bloquer ${target.firstName} ?`,
          "Vous ne vous verrez plus et ne pourrez plus vous écrire. Cette personne n'est pas prévenue.",
          "Bloquer",
          true
        ))
      ) {
        return false;
      }
      await safetyApi.block(target.userId);
      showToast(`${target.firstName} est bloqué·e.`, "success");
      refreshAfterSafetyAction(target.userId);
      return true;
    }
    if (choice === "report") {
      return await reportMember(target);
    }
  } catch (e) {
    showToast(errorMessage(e), "error");
  }
  return false;
}
