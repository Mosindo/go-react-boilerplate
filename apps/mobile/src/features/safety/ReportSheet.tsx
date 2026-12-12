import React, { useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import type { ReportReason } from "../../api/types";
import { useTheme } from "../../theme";
import { Button, Chip, InlineError, Input, Sheet, Text, showToast } from "../../shared/ui";
import { reportReasonLabels } from "../profile/labels";
import { useSafetyActions } from "./useSafetyActions";

type ReportSheetProps = {
  visible: boolean;
  userId: string;
  name: string;
  onClose: () => void;
  onDone: () => void;
};

const REASONS = Object.keys(reportReasonLabels) as ReportReason[];

export function ReportSheet({ visible, userId, name, onClose, onDone }: ReportSheetProps) {
  const { spacing } = useTheme();
  const { report } = useSafetyActions();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");

  function submit() {
    if (!reason) {
      return;
    }
    report.mutate(
      { userId, reason, details },
      {
        onSuccess: () => {
          showToast({ title: "Thanks for telling us", body: `${name} has been blocked and our team will review the report.`, tone: "success" });
          setReason(null);
          setDetails("");
          onDone();
        }
      }
    );
  }

  return (
    <Sheet visible={visible} title={`Report ${name}`} onClose={onClose} testID="report-sheet">
      <Text tone="muted" style={{ marginBottom: spacing.md }}>
        Reports are confidential. {name} won&apos;t know it was you, and they&apos;ll be blocked automatically.
      </Text>
      <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8, marginBottom: spacing.md }}>
        {REASONS.map((item) => (
          <Chip key={item} label={reportReasonLabels[item]} selected={reason === item} onPress={() => setReason(item)} testID={`report-reason-${item}`} />
        ))}
      </View>
      <Input
        label="Anything else? (optional)"
        value={details}
        onChangeText={setDetails}
        multiline
        maxLength={1000}
        testID="report-details-input"
      />
      <InlineError message={report.isError ? errorMessage(report.error) : null} />
      <Button
        label="Send report"
        variant="danger"
        fullWidth
        disabled={!reason}
        loading={report.isPending}
        onPress={submit}
        style={{ marginTop: spacing.md }}
        testID="report-submit-button"
      />
    </Sheet>
  );
}
