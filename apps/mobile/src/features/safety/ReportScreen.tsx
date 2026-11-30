import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { safetyApi } from "../../api/endpoints";
import type { ReportReason } from "../../api/types";
import { errorMessage } from "../../lib/errors";
import { reportReasonLabels } from "../../lib/format";
import { queryKeys } from "../../lib/queryKeys";
import type { RootStackParamList } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Header, Screen, Text, TextField, useFeedback } from "../../ui";

const reasons = Object.keys(reportReasonLabels) as ReportReason[];

export function ReportScreen({ navigation, route }: NativeStackScreenProps<RootStackParamList, "Report">) {
  const { userId, firstName } = route.params;
  const { colors, radii } = useTheme();
  const { toast } = useFeedback();
  const client = useQueryClient();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");

  const report = useMutation({
    mutationFn: () => safetyApi.report(userId, reason ?? "other", details.trim(), true),
    onSuccess: () => {
      toast("Merci. Votre signalement a été transmis et ce membre est bloqué.", "success");
      void client.invalidateQueries({ queryKey: queryKeys.conversations });
      void client.invalidateQueries({ queryKey: queryKeys.discover });
      void client.invalidateQueries({ queryKey: queryKeys.likes });
      navigation.popToTop();
    },
    onError: (err) => toast(errorMessage(err), "danger")
  });

  return (
    <Screen keyboard scroll testID="report-screen">
      <Header back title={`Signaler ${firstName}`} />
      <View style={styles.body}>
        <Text tone="muted">Votre signalement est confidentiel. {firstName} sera aussi bloqué·e pour vous protéger.</Text>
        <View accessibilityRole="radiogroup" style={styles.options}>
          {reasons.map((r) => (
            <Pressable
              accessibilityRole="radio"
              accessibilityState={{ selected: reason === r }}
              key={r}
              onPress={() => setReason(r)}
              style={[
                styles.option,
                { borderRadius: radii.md, borderColor: reason === r ? colors.primary : colors.border, backgroundColor: colors.surface }
              ]}
              testID={`report-reason-${r}`}
            >
              <Ionicons
                color={reason === r ? colors.primary : colors.textSubtle}
                name={reason === r ? "radio-button-on" : "radio-button-off"}
                size={20}
              />
              <Text>{reportReasonLabels[r]}</Text>
            </Pressable>
          ))}
        </View>
        <TextField
          hint={`${details.length}/1000`}
          label="Détails (facultatif)"
          maxLength={1000}
          multiline
          onChangeText={setDetails}
          value={details}
        />
        <Button
          disabled={!reason}
          label="Envoyer le signalement"
          loading={report.isPending}
          onPress={() => report.mutate()}
          testID="report-submit"
          variant="danger"
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  body: {
    gap: 18,
    paddingTop: 8
  },
  options: {
    gap: 8
  },
  option: {
    flexDirection: "row",
    alignItems: "center",
    gap: 12,
    padding: 14,
    borderWidth: 1
  }
});
