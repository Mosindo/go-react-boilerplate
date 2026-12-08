import React, { useState } from "react";
import { Modal, Pressable, ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import { errorMessage } from "../api/client";
import { useSafetyActions } from "../api/hooks";
import type { ReportReason } from "../api/types";
import { markHandled } from "../lib/handledProfiles";
import { useTheme } from "../theme/ThemeProvider";
import { ActionSheet, Button, Chip, ChipGroup, Text, TextField, toast, type SheetAction } from "../ui";

const reasons: { value: ReportReason; label: string }[] = [
  { value: "fake_profile", label: "Fake profile or scam" },
  { value: "inappropriate_content", label: "Inappropriate photos or content" },
  { value: "harassment", label: "Harassment or threats" },
  { value: "spam", label: "Spam or advertising" },
  { value: "underage", label: "Appears to be under 18" },
  { value: "other", label: "Something else" }
];

type Options = {
  userId: string;
  name: string;
  matchId?: string;
  /** Called after the relationship ends (unmatch, block, report). */
  onEnded?: () => void;
};

type Mode = "menu" | "confirmUnmatch" | "confirmBlock" | "report" | null;

export function useSafetyMenu({ userId, name, matchId, onEnded }: Options) {
  const t = useTheme();
  const insets = useSafeAreaInsets();
  const actions = useSafetyActions();
  const [mode, setMode] = useState<Mode>(null);
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");

  const ended = (message: string) => {
    markHandled(userId);
    toast(message, "success");
    onEnded?.();
  };

  const menu: SheetAction[] = [
    ...(matchId ? [{ label: `Unmatch ${name}`, onPress: () => setMode("confirmUnmatch"), testID: "safety-unmatch" }] : []),
    { label: `Block ${name}`, destructive: true, onPress: () => setMode("confirmBlock"), testID: "safety-block" },
    { label: `Report ${name}`, destructive: true, onPress: () => setMode("report"), testID: "safety-report" }
  ];

  const submitReport = async () => {
    if (!reason) {
      return;
    }
    try {
      await actions.report.mutateAsync({ userId, reason, details: details.trim() });
      setMode(null);
      setReason(null);
      setDetails("");
      ended(`Thanks. ${name} has been reported and blocked.`);
    } catch (e) {
      toast(errorMessage(e), "error");
    }
  };

  const element = (
    <>
      <ActionSheet visible={mode === "menu"} title={name} actions={menu} onClose={() => setMode((m) => (m === "menu" ? null : m))} />
      <ActionSheet
        visible={mode === "confirmUnmatch"}
        title={`Unmatch ${name}?`}
        message="The conversation will disappear for both of you. This cannot be undone."
        actions={[
          {
            label: "Unmatch",
            destructive: true,
            testID: "confirm-unmatch",
            onPress: () =>
              matchId &&
              actions.unmatch.mutate(matchId, {
                onSuccess: () => ended(`You unmatched ${name}.`),
                onError: (e) => toast(errorMessage(e), "error")
              })
          }
        ]}
        onClose={() => setMode((m) => (m === "confirmUnmatch" ? null : m))}
      />
      <ActionSheet
        visible={mode === "confirmBlock"}
        title={`Block ${name}?`}
        message="You won't see each other anymore and any conversation ends. They are not told that you blocked them."
        actions={[
          {
            label: "Block",
            destructive: true,
            testID: "confirm-block",
            onPress: () =>
              actions.block.mutate(userId, {
                onSuccess: () => ended(`${name} is blocked.`),
                onError: (e) => toast(errorMessage(e), "error")
              })
          }
        ]}
        onClose={() => setMode((m) => (m === "confirmBlock" ? null : m))}
      />
      <Modal visible={mode === "report"} transparent animationType="fade" onRequestClose={() => setMode(null)}>
        <View style={{ flex: 1, backgroundColor: t.colors.overlay, justifyContent: "flex-end" }}>
          <View
            style={{
              backgroundColor: t.colors.surface,
              borderTopLeftRadius: t.radii.xl,
              borderTopRightRadius: t.radii.xl,
              maxHeight: "85%",
              width: "100%",
              maxWidth: 640,
              alignSelf: "center",
              paddingBottom: insets.bottom + t.spacing.md
            }}
          >
            <ScrollView contentContainerStyle={{ padding: t.spacing.lg, gap: t.spacing.md }} keyboardShouldPersistTaps="handled">
              <Text variant="heading">Report {name}</Text>
              <Text tone="muted">Reports are confidential. {name} will also be blocked so you are protected right away.</Text>
              <ChipGroup>
                {reasons.map((r) => (
                  <Chip
                    key={r.value}
                    label={r.label}
                    selected={reason === r.value}
                    onPress={() => setReason(r.value)}
                    testID={`reason-${r.value}`}
                  />
                ))}
              </ChipGroup>
              <TextField
                label="Details (optional)"
                value={details}
                onChangeText={setDetails}
                multiline
                maxLength={1000}
                counter
                placeholder="Anything that helps our moderation team"
              />
              <Button
                label="Send report"
                variant="primary"
                onPress={submitReport}
                disabled={!reason}
                loading={actions.report.isPending}
                testID="report-submit"
              />
              <Pressable accessibilityRole="button" onPress={() => setMode(null)} style={{ alignItems: "center", padding: t.spacing.sm }}>
                <Text variant="label" tone="muted">
                  Cancel
                </Text>
              </Pressable>
            </ScrollView>
          </View>
        </View>
      </Modal>
    </>
  );

  return { open: () => setMode("menu"), element };
}
