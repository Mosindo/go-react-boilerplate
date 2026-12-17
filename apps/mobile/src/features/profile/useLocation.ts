import * as Location from "expo-location";
import { useState } from "react";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import type { Me } from "../../api/types";
import { toast } from "../../ui";

/**
 * Requests foreground location once, on explicit user action. Coordinates
 * are sent to the API, which coarsens them (~1 km) before storing.
 */
export function useLocationUpdate(onMe: (me: Me) => void) {
  const [busy, setBusy] = useState(false);

  const update = async (): Promise<boolean> => {
    setBusy(true);
    try {
      const permission = await Location.requestForegroundPermissionsAsync();
      if (!permission.granted) {
        toast("Autorise la localisation pour voir des profils près de toi.", "error");
        return false;
      }
      const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
      let city: string | undefined;
      try {
        const [place] = await Location.reverseGeocodeAsync({ latitude: position.coords.latitude, longitude: position.coords.longitude });
        city = place?.city ?? place?.subregion ?? undefined;
      } catch {
        city = undefined; // Reverse geocoding is optional (unavailable on some platforms).
      }
      onMe(await profileApi.updateLocation(position.coords.latitude, position.coords.longitude, city));
      return true;
    } catch (error) {
      toast(errorMessage(error, "Impossible de récupérer ta position."), "error");
      return false;
    } finally {
      setBusy(false);
    }
  };

  return { busy, update };
}
