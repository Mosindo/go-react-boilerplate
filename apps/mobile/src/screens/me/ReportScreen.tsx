import React, { useState } from "react";
import { Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { queryKeys } from "../../api/queryKeys";
import { reportUser } from "../../api/safety";
import type { ReportReason } from "../../api/types";
import { useAuth } from "../../auth/AuthProvider";
import { swipedSet } from "../../features/discover/swiped";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, Screen, Text, TextField, useToast } from "../../ui";

const reasons: { value: ReportReason; label: string }[] = [
  { value: "fake_profile", label: "Faux profil ou usurpation" },
  { value: "inappropriate_content", label: "Photos ou contenu inapproprié" },
  { value: "harassment", label: "Harcèlement ou propos offensants" },
  { value: "spam", label: "Spam, arnaque ou publicité" },
  { value: "underage", label: "Personne mineure" },
  { value: "other", label: "Autre" }
];

export default function ReportScreen({ navigation, route }: AppScreenProps<"Report">) {
  const { userId, firstName } = route.params;
  const { colors, radii } = useTheme();
  const { user } = useAuth();
  const toast = useToast();
  const queryClient = useQueryClient();
  const [reason, setReason] = useState<ReportReason | null>(null);
  const [details, setDetails] = useState("");
  const [loading, setLoading] = useState(false);

  const submit = async () => {
    if (!reason) return;
    setLoading(true);
    try {
      await reportUser(userId, reason, details.trim());
      swipedSet(user?.id ?? "anonymous").add(userId);
      void queryClient.invalidateQueries({ queryKey: queryKeys.conversations });
      toast.show("Merci. Signalement envoyé, ce membre est bloqué.", "success");
      navigation.popToTop();
    } catch (error) {
      toast.show(errorMessage(error), "error");
      setLoading(false);
    }
  };

  return (
    <Screen
      scroll
      keyboard
      edges={["left", "right", "bottom"]}
      contentStyle={styles.content}
      footer={
        <Button
          label="Envoyer le signalement"
          onPress={() => void submit()}
          disabled={!reason}
          loading={loading}
          style={styles.footer}
          testID="submit-report"
        />
      }
    >
      <Text tone="muted">
        Pourquoi signalez-vous {firstName} ? Votre signalement est confidentiel et ce membre sera aussi bloqué pour
        vous.
      </Text>
      <View style={styles.reasons} accessibilityRole="radiogroup">
        {reasons.map((r) => {
          const selected = r.value === reason;
          return (
            <Pressable
              key={r.value}
              accessibilityRole="radio"
              accessibilityState={{ checked: selected }}
              onPress={() => setReason(r.value)}
              style={[
                styles.reason,
                {
                  borderRadius: radii.md,
                  borderColor: selected ? colors.primary : colors.border,
                  backgroundColor: colors.surface
                }
              ]}
            >
              <Ionicons
                name={selected ? "radio-button-on" : "radio-button-off"}
                size={20}
                color={selected ? colors.primary : colors.textSubtle}
              />
              <Text style={styles.flex}>{r.label}</Text>
            </Pressable>
          );
        })}
      </View>
      <TextField label="Précisions (facultatif)" value={details} onChangeText={setDetails} multiline maxLength={1000} />
      <Text variant="caption" tone="subtle">
        En cas de danger immédiat, contactez les services d’urgence (112).
      </Text>
    </Screen>
  );
}

const styles = StyleSheet.create({
  content: { gap: 16, paddingTop: 16, maxWidth: 560, width: "100%", alignSelf: "center" },
  reasons: { gap: 10 },
  reason: { flexDirection: "row", alignItems: "center", gap: 12, padding: 14, borderWidth: 1.5 },
  flex: { flex: 1 },
  footer: { margin: 16 }
});
