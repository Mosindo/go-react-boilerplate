import React, { useState } from "react";
import { StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../api/client";
import { profileApi } from "../api/endpoints";
import { useSetMyProfile } from "../hooks/queries";
import { colors, radii, spacing } from "../theme/tokens";
import { Button, Text, showToast } from "../ui";
import { getCoarsePosition } from "../utils/media";

export function LocationCard({ hasLocation }: { hasLocation: boolean }) {
  const setProfile = useSetMyProfile();
  const [loading, setLoading] = useState(false);

  const share = async () => {
    setLoading(true);
    try {
      const position = await getCoarsePosition();
      if ("error" in position) {
        showToast(position.error, "error");
        return;
      }
      setProfile(await profileApi.setLocation(position.latitude, position.longitude));
      showToast("Position mise à jour (arrondie à ~1 km).", "success");
    } catch (error) {
      showToast(errorMessage(error), "error");
    } finally {
      setLoading(false);
    }
  };

  const clear = async () => {
    setLoading(true);
    try {
      setProfile(await profileApi.clearLocation());
    } catch (error) {
      showToast(errorMessage(error), "error");
    } finally {
      setLoading(false);
    }
  };

  return (
    <View style={styles.card}>
      <View style={styles.row}>
        <Ionicons name={hasLocation ? "location" : "location-outline"} size={22} color={colors.gold} />
        <Text variant="label" style={styles.flex}>
          {hasLocation ? "Position partagée" : "Position non partagée"}
        </Text>
      </View>
      <Text variant="caption" tone="muted">
        Nous arrondissons votre position à environ 1 km et n’affichons qu’une distance approximative. Votre position
        exacte n’est jamais stockée ni montrée.
      </Text>
      <View style={styles.row}>
        <Button
          label={hasLocation ? "Actualiser" : "Partager ma position"}
          variant={hasLocation ? "secondary" : "primary"}
          onPress={share}
          loading={loading}
          style={styles.flex}
          testID="location-share"
        />
        {hasLocation ? <Button label="Retirer" variant="ghost" onPress={clear} disabled={loading} /> : null}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    backgroundColor: colors.surface,
    borderColor: colors.border,
    borderWidth: 1,
    borderRadius: radii.lg,
    padding: spacing.md,
    gap: spacing.sm
  },
  row: { flexDirection: "row", alignItems: "center", gap: spacing.sm },
  flex: { flex: 1 }
});
