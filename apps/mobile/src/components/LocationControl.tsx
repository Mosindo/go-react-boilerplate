import React, { useState } from "react";
import { View } from "react-native";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../api/client";
import { profileApi } from "../api/profile";
import { queryKeys } from "../api/queryKeys";
import { currentCoarseLocation } from "../lib/device";
import { useTheme } from "../theme/ThemeProvider";
import { Button, Text, toast } from "../ui";

export function LocationControl({ hasLocation }: { hasLocation: boolean }) {
  const t = useTheme();
  const queryClient = useQueryClient();
  const [busy, setBusy] = useState(false);

  const update = async () => {
    setBusy(true);
    try {
      const { latitude, longitude } = await currentCoarseLocation();
      await profileApi.updateLocation(latitude, longitude);
      await queryClient.invalidateQueries({ queryKey: queryKeys.profile });
      void queryClient.invalidateQueries({ queryKey: queryKeys.candidates });
      toast("Approximate location updated.", "success");
    } catch (e) {
      toast(errorMessage(e), "error");
    } finally {
      setBusy(false);
    }
  };

  const clear = async () => {
    setBusy(true);
    try {
      await profileApi.clearLocation();
      await queryClient.invalidateQueries({ queryKey: queryKeys.profile });
      void queryClient.invalidateQueries({ queryKey: queryKeys.candidates });
    } catch (e) {
      toast(errorMessage(e), "error");
    } finally {
      setBusy(false);
    }
  };

  return (
    <View style={{ gap: t.spacing.sm }}>
      <Text variant="caption" tone="muted">
        We store an approximate area (about 1 km), never your exact position. Others only see a rounded distance.
      </Text>
      <Button
        label={hasLocation ? "Refresh my location" : "Use my location"}
        icon="navigate-outline"
        variant="secondary"
        onPress={update}
        loading={busy}
      />
      {hasLocation ? <Button label="Forget my location" variant="ghost" onPress={clear} disabled={busy} /> : null}
    </View>
  );
}
