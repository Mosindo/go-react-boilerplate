import React, { useState } from "react";
import { Modal, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../api/client";
import { discoveryApi, safetyApi } from "../api/endpoints";
import { useAppNavigation } from "../navigation/hooks";
import { queryClient, queryKeys } from "../state/queryClient";
import { radii, spacing, useTheme } from "../theme";
import { ConfirmDialog, Text, showToast } from "../ui";

type Action = "unmatch" | "block" | null;

/**
 * Bottom sheet with the member-level actions available from a profile or a
 * conversation: view profile, hide conversation, unmatch, block, report.
 */
export function SafetyMenu({
  visible,
  onClose,
  userId,
  firstName,
  matchId,
  onViewProfile,
  onHideConversation,
  onRemoved
}: {
  visible: boolean;
  onClose: () => void;
  userId: string;
  firstName: string;
  matchId?: string;
  onViewProfile?: () => void;
  onHideConversation?: () => void;
  onRemoved: () => void;
}) {
  const { colors } = useTheme();
  const navigation = useAppNavigation();
  const [confirm, setConfirm] = useState<Action>(null);
  const [busy, setBusy] = useState(false);

  const items: { icon: keyof typeof Ionicons.glyphMap; label: string; danger?: boolean; onPress: () => void; testID: string }[] =
    [];
  if (onViewProfile) {
    items.push({ icon: "person-circle-outline", label: "Voir le profil", onPress: onViewProfile, testID: "menu-view-profile" });
  }
  if (onHideConversation) {
    items.push({
      icon: "eye-off-outline",
      label: "Supprimer la conversation (pour moi)",
      onPress: onHideConversation,
      testID: "menu-hide"
    });
  }
  if (matchId) {
    items.push({
      icon: "heart-dislike-outline",
      label: "Annuler le match",
      danger: true,
      onPress: () => setConfirm("unmatch"),
      testID: "menu-unmatch"
    });
  }
  items.push({
    icon: "ban-outline",
    label: `Bloquer ${firstName}`,
    danger: true,
    onPress: () => setConfirm("block"),
    testID: "menu-block"
  });
  items.push({
    icon: "flag-outline",
    label: `Signaler ${firstName}`,
    danger: true,
    onPress: () => {
      onClose();
      navigation.navigate("Report", { userId, firstName });
    },
    testID: "menu-report"
  });

  async function runConfirmed() {
    setBusy(true);
    try {
      if (confirm === "unmatch" && matchId) {
        await discoveryApi.unmatch(matchId);
        showToast("Match annulé.", "success");
      } else if (confirm === "block") {
        await safetyApi.block(userId);
        showToast(`${firstName} est bloqué·e.`, "success");
        void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
      }
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      setConfirm(null);
      onClose();
      onRemoved();
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <Modal animationType="slide" onRequestClose={onClose} transparent visible={visible && !confirm}>
        <Pressable
          accessibilityLabel="Fermer le menu"
          onPress={onClose}
          style={[styles.backdrop, { backgroundColor: colors.overlay }]}
        >
          <Pressable style={[styles.sheet, { backgroundColor: colors.surface }]}>
            <View style={[styles.handle, { backgroundColor: colors.border }]} />
            {items.map((item) => (
              <Pressable
                accessibilityRole="button"
                key={item.label}
                onPress={item.onPress}
                style={({ pressed }) => [styles.item, pressed ? { backgroundColor: colors.surfaceAlt } : null]}
                testID={item.testID}
              >
                <Ionicons color={item.danger ? colors.danger : colors.text} name={item.icon} size={22} />
                <Text style={{ color: item.danger ? colors.danger : colors.text }} variant="label">
                  {item.label}
                </Text>
              </Pressable>
            ))}
          </Pressable>
        </Pressable>
      </Modal>
      <ConfirmDialog
        confirmLabel={confirm === "block" ? "Bloquer" : "Annuler le match"}
        destructive
        loading={busy}
        message={
          confirm === "block"
            ? `${firstName} ne pourra plus vous voir ni vous écrire, et votre conversation sera supprimée. Vous pourrez débloquer depuis les réglages.`
            : `La conversation avec ${firstName} sera supprimée pour vous deux.`
        }
        onCancel={() => setConfirm(null)}
        onConfirm={runConfirmed}
        title={confirm === "block" ? `Bloquer ${firstName} ?` : "Annuler ce match ?"}
        visible={!!confirm}
      />
    </>
  );
}

const styles = StyleSheet.create({
  backdrop: { flex: 1, justifyContent: "flex-end" },
  sheet: {
    borderTopLeftRadius: radii.lg,
    borderTopRightRadius: radii.lg,
    padding: spacing.md,
    paddingBottom: spacing.xl,
    gap: 2,
    width: "100%",
    maxWidth: 640,
    alignSelf: "center"
  },
  handle: { alignSelf: "center", width: 40, height: 4, borderRadius: 2, marginBottom: spacing.sm },
  item: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.md,
    minHeight: 52,
    paddingHorizontal: spacing.sm,
    borderRadius: radii.sm
  }
});
