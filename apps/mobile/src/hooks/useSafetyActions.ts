import { useCallback } from "react";
import { Alert, Platform } from "react-native";
import { unmatch } from "../api/matching";
import { blockUser } from "../api/safety";
import { showToast } from "../shared/feedback";
import { queryClient, queryKeys } from "./queryClient";

export function confirmAction(title: string, message: string, confirmLabel: string, onConfirm: () => void) {
  if (Platform.OS === "web") {
    if (globalThis.confirm?.(`${title}\n\n${message}`)) onConfirm();
    return;
  }
  Alert.alert(title, message, [
    { text: "Annuler", style: "cancel" },
    { text: confirmLabel, style: "destructive", onPress: onConfirm }
  ]);
}

function refreshAfterSafetyChange(userId: string) {
  void queryClient.invalidateQueries({ queryKey: queryKeys.chats });
  void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
  queryClient.removeQueries({ queryKey: queryKeys.messages(userId) });
  queryClient.removeQueries({ queryKey: queryKeys.profile(userId) });
}

/** Block / unmatch flows with confirmation, shared by profile and chat screens. */
export function useSafetyActions(onDone: () => void) {
  const block = useCallback(
    (userId: string, firstName: string) =>
      confirmAction(
        `Bloquer ${firstName} ?`,
        "Vous ne vous verrez plus nulle part et votre conversation sera supprimée. Cette personne n'est pas prévenue.",
        "Bloquer",
        () => {
          blockUser(userId)
            .then(() => {
              refreshAfterSafetyChange(userId);
              showToast(`${firstName} a été bloqué·e.`, "success");
              onDone();
            })
            .catch((err: Error) => showToast(err.message, "danger"));
        }
      ),
    [onDone]
  );

  const endMatch = useCallback(
    (userId: string, firstName: string) =>
      confirmAction(
        `Annuler le match avec ${firstName} ?`,
        "La conversation sera supprimée pour vous deux. Vous ne vous recroiserez plus dans Découvrir.",
        "Annuler le match",
        () => {
          unmatch(userId)
            .then(() => {
              refreshAfterSafetyChange(userId);
              showToast("Match annulé.", "info");
              onDone();
            })
            .catch((err: Error) => showToast(err.message, "danger"));
        }
      ),
    [onDone]
  );

  return { block, endMatch };
}
