import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { errorMessage } from "../../api/client";
import { safetyApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import type { ReportReason } from "../../api/types";
import type { MainStackParamList } from "../../navigation/types";
import { AppText, Button, Chip, Header, Screen, TextField, showToast } from "../../ui";

type Props = NativeStackScreenProps<MainStackParamList, "Report">;

const REASONS: { value: ReportReason; label: string }[] = [
  { value: "fake_profile", label: "Faux profil" },
  { value: "inappropriate_content", label: "Contenu inapproprié" },
  { value: "harassment", label: "Harcèlement" },
  { value: "spam", label: "Spam ou arnaque" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre" }
];

export default function ReportScreen({ navigation, route }: Props) {
  const { userId, firstName } = route.params;
  const queryClient = useQueryClient();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const [busy, setBusy] = useState<"report" | "block" | null>(null);

  const done = (message: string) => {
    void queryClient.invalidateQueries({ queryKey: queryKeys.matches });
    void queryClient.invalidateQueries({ queryKey: queryKeys.likes });
    void queryClient.invalidateQueries({ queryKey: queryKeys.blocks });
    queryClient.removeQueries({ queryKey: queryKeys.profile(userId) });
    showToast(message, "success");
    navigation.navigate("Tabs", { screen: "Discover" });
  };

  const run = async (kind: "report" | "block") => {
    setBusy(kind);
    try {
      if (kind === "report" && reason) {
        await safetyApi.report(userId, reason, details.trim());
        done("Merci. Le signalement a été transmis et la personne est bloquée.");
      } else {
        await safetyApi.block(userId);
        done(`${firstName} est bloqué·e.`);
      }
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setBusy(null);
    }
  };

  return (
    <Screen edges={["top", "bottom"]} keyboard scroll testID="report-screen">
      <Header onBack={navigation.goBack} title={`Signaler ${firstName}`} />
      <AppText tone="muted">
        Votre signalement est confidentiel : {firstName} ne saura pas qu’il vient de vous. Signaler bloque aussi la
        personne et supprime votre éventuelle conversation.
      </AppText>
      <View style={styles.chips}>
        {REASONS.map((r) => (
          <Chip
            key={r.value}
            label={r.label}
            onPress={() => setReason(r.value)}
            selected={reason === r.value}
            testID={`reason-${r.value}`}
          />
        ))}
      </View>
      <TextField
        label="Détails (facultatif)"
        maxCount={1000}
        maxLength={1000}
        multiline
        onChangeText={setDetails}
        value={details}
      />
      <Button
        disabled={!reason || busy !== null}
        label="Envoyer le signalement"
        loading={busy === "report"}
        onPress={() => run("report")}
        testID="report-submit"
        variant="danger"
      />
      <AppText align="center" tone="subtle" variant="caption">
        ou
      </AppText>
      <Button
        disabled={busy !== null}
        icon="ban-outline"
        label={`Bloquer ${firstName} sans signaler`}
        loading={busy === "block"}
        onPress={() => run("block")}
        testID="block-only"
        variant="secondary"
      />
      <AppText tone="subtle" variant="caption">
        En cas de danger immédiat, contactez les services d’urgence (112).
      </AppText>
    </Screen>
  );
}

const styles = StyleSheet.create({
  chips: { flexDirection: "row", flexWrap: "wrap", gap: 8 }
});
