import React, { useState } from "react";
import { View } from "react-native";
import * as Location from "expo-location";
import { errorMessage } from "../../api/client";
import { useClearLocation, useSaveLocation } from "../../hooks/useProfile";
import { useTheme } from "../../theme";
import { Button, InlineError, Text } from "../../shared/ui";

type LocationControlProps = {
  hasLocation: boolean;
  onSaved?: () => void;
  testID?: string;
};

/**
 * Requests foreground location only on an explicit tap, with low accuracy.
 * The API rounds coordinates to ~1 km and never exposes them to other users.
 */
export function LocationControl({ hasLocation, onSaved, testID }: LocationControlProps) {
  const { spacing } = useTheme();
  const saveLocation = useSaveLocation();
  const clearLocation = useClearLocation();
  const [locating, setLocating] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function share() {
    setError(null);
    setLocating(true);
    try {
      const permission = await Location.requestForegroundPermissionsAsync();
      if (!permission.granted) {
        setError("Location permission was declined. You can still use Lueur without distance filters.");
        return;
      }
      const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
      await saveLocation.mutateAsync({ latitude: position.coords.latitude, longitude: position.coords.longitude });
      onSaved?.();
    } catch (locationError) {
      setError(errorMessage(locationError, "We couldn't get your location."));
    } finally {
      setLocating(false);
    }
  }

  return (
    <View style={{ gap: spacing.sm }}>
      <Text tone="muted">
        {hasLocation
          ? "Your approximate area is saved. Others only see a rounded distance, never your position."
          : "Share an approximate location to see people nearby. Others only see a rounded distance."}
      </Text>
      <Button
        label={hasLocation ? "Update my location" : "Use my location"}
        variant={hasLocation ? "secondary" : "primary"}
        loading={locating}
        onPress={share}
        testID={testID}
      />
      {hasLocation ? (
        <Button
          label="Remove my location"
          variant="ghost"
          loading={clearLocation.isPending}
          onPress={() => clearLocation.mutate()}
        />
      ) : null}
      <InlineError message={error ?? (clearLocation.isError ? errorMessage(clearLocation.error) : null)} />
    </View>
  );
}
