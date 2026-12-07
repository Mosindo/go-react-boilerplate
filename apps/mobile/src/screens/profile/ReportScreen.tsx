import { Ionicons } from "@expo/vector-icons";
import { useMutation } from "@tanstack/react-query";
import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { safetyApi } from "../../api/endpoints";
import type { ReportReason } from "../../api/types";
import { errorMessage } from "../../lib/errors";
import type { RootScreenProps } from "../../navigation/types";
import { queryClient } from "../../state/AuthProvider";
import { keys } from "../../state/queries";
import { showToast } from "../../state/toast";
import { useTheme } from "../../theme/ThemeProvider";
import { Banner, Button, Header, Screen, Text, TextField } from "../../ui";

const reasons: { value: ReportReason; label: string }[] = [
  { value: "fake_profile", label: "Faux profil ou usurpation" },
  { value: "inappropriate_content", label: "Photos ou contenu inappropriés" },
  { value: "harassment", label: "Harcèlement ou propos offensants" },
  { value: "spam", label: "Arnaque, spam ou publicité" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre" }
];

export function ReportScreen({ navigation, route }: RootScreenProps<"Report">) {
  const { userId, firstName } = route.params;
  const { colors } = useTheme();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");

  const report = useMutation({
    mutationFn: () => safetyApi.report(userId, reason as ReportReason, details),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: keys.conversations });
      void queryClient.invalidateQueries({ queryKey: keys.blocks });
      showToast(`Merci. ${firstName} a été signalé·e et bloqué·e.`, { tone: "success" });
      navigation.navigate("Tabs");
    }
  });

  return (
    <Screen scroll keyboard testID="report-screen">
      <Header onBack={navigation.goBack} title={`Signaler ${firstName}`} />
      <View style={styles.form}>
        <Text tone="muted">Votre signalement est confidentiel. La personne sera aussi bloquée : vous ne la verrez plus.</Text>
        {report.error ? <Banner message={errorMessage(report.error)} /> : null}
        <View accessibilityRole="radiogroup">
          {reasons.map((r) => (
            <Pressable
              key={r.value}
              accessibilityRole="radio"
              accessibilityState={{ checked: reason === r.value }}
              onPress={() => setReason(r.value)}
              style={styles.option}
            >
              <Ionicons
                name={reason === r.value ? "radio-button-on" : "radio-button-off"}
                size={22}
                color={reason === r.value ? colors.primary : colors.textMuted}
              />
              <Text>{r.label}</Text>
            </Pressable>
          ))}
        </View>
        <TextField
          label="Détails (facultatif)"
          value={details}
          onChangeText={setDetails}
          multiline
          maxLength={1000}
          maxLengthCounter={1000}
        />
        <Button
          label="Envoyer le signalement"
          variant="danger"
          disabled={!reason}
          loading={report.isPending}
          onPress={() => report.mutate()}
        />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  form: { gap: 16, paddingTop: 8, maxWidth: 560, width: "100%", alignSelf: "center" },
  option: { flexDirection: "row", alignItems: "center", gap: 12, paddingVertical: 12 }
});
