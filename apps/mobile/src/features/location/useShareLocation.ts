import { useCallback, useState } from "react";
import * as Location from "expo-location";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/dating";
import { queryKeys } from "../../lib/queryClient";

/** Rounds to ~1 km before anything leaves the device. */
const coarse = (value: number) => Math.round(value * 100) / 100;

/**
 * Asks for foreground location only when the member chooses to share it, then sends a coarse
 * position. The exact position is never stored or sent.
 */
export function useShareLocation() {
  const queryClient = useQueryClient();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const share = useCallback(async (): Promise<boolean> => {
    setPending(true);
    setError(null);
    try {
      const permission = await Location.requestForegroundPermissionsAsync();
      if (permission.status !== "granted") {
        setError("Autorisez l'accès à votre position approximative pour découvrir des profils près de chez vous.");
        return false;
      }
      const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
      const latitude = coarse(position.coords.latitude);
      const longitude = coarse(position.coords.longitude);
      let city: string | undefined;
      try {
        const [place] = await Location.reverseGeocodeAsync({ latitude, longitude });
        city = place?.city ?? place?.subregion ?? place?.region ?? undefined;
      } catch {
        city = undefined;
      }
      await profileApi.saveLocation(latitude, longitude, city);
      await queryClient.invalidateQueries({ queryKey: queryKeys.myProfile });
      await queryClient.invalidateQueries({ queryKey: queryKeys.discovery });
      return true;
    } catch (err) {
      setError(errorMessage(err, "Impossible de récupérer votre position."));
      return false;
    } finally {
      setPending(false);
    }
  }, [queryClient]);

  return { share, pending, error };
}
