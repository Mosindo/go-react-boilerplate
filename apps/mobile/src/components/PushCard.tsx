import { useFocusEffect } from "@react-navigation/native";
import React, { useCallback, useState } from "react";
import { AppState, Linking } from "react-native";
import { pushStatus, registerPush, type PushStatus } from "../push";
import { useTheme } from "../theme";
import { Button, Card, Text } from "../ui";

/** Offers to turn on phone notifications; renders nothing when they are on or do not exist here. */
export function PushCard() {
  const { colors, spacing } = useTheme();
  const [status, setStatus] = useState<PushStatus>("unsupported");
  const [busy, setBusy] = useState(false);

  useFocusEffect(
    useCallback(() => {
      let active = true;
      const refresh = async () => {
        const current = await pushStatus();
        if (active) setStatus(current);
      };
      void refresh();
      // Back from the system settings: register if they were just allowed.
      const subscription = AppState.addEventListener("change", (state) => {
        if (state === "active") {
          void registerPush().then((current) => active && setStatus(current));
        }
      });
      return () => {
        active = false;
        subscription.remove();
      };
    }, [])
  );

  if (status === "unsupported" || status === "granted") return null;

  const enable = async () => {
    if (status === "blocked") {
      await Linking.openSettings();
      return;
    }
    setBusy(true);
    setStatus(await registerPush({ ask: true }));
    setBusy(false);
  };

  return (
    <Card style={{ backgroundColor: colors.primarySoft, borderColor: colors.primarySoft, marginBottom: spacing.md }}>
      <Text weight="semibold">Ne manquez pas une réponse</Text>
      <Text variant="label" tone="muted">
        Soyez prévenu d’un match ou d’un message quand l’app est fermée. Aucun nom ni message n’apparaît sur l’écran verrouillé.
      </Text>
      <Button
        label={status === "blocked" ? "Ouvrir les réglages" : "Activer les notifications"}
        icon="notifications-outline"
        variant="secondary"
        onPress={enable}
        loading={busy}
        testID="push-enable"
      />
    </Card>
  );
}
