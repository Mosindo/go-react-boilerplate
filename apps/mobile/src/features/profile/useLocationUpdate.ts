import { useMutation, useQueryClient } from "@tanstack/react-query";
import * as Location from "expo-location";
import { Platform } from "react-native";
import { errorMessage } from "../../api/client";
import { profileApi } from "../../api/endpoints";
import { queryKeys } from "../../api/queryKeys";
import { showToast } from "../../ui";

class PermissionDenied extends Error {}

/**
 * Reads the device position once, only when the user asks for it. The API
 * rounds coordinates to ~1 km before storing them and never shares them;
 * other members only see an approximate distance.
 */
export function useLocationUpdate(onDone?: () => void) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      const permission = await Location.requestForegroundPermissionsAsync();
      if (!permission.granted) {
        throw new PermissionDenied();
      }
      const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
      const { latitude, longitude } = position.coords;
      let city = "";
      if (Platform.OS !== "web") {
        try {
          const [place] = await Location.reverseGeocodeAsync({ latitude, longitude });
          city = place?.city ?? place?.subregion ?? place?.region ?? "";
        } catch {
          city = "";
        }
      }
      return profileApi.updateLocation(latitude, longitude, city);
    },
    onSuccess: (me) => {
      queryClient.setQueryData(queryKeys.me, me);
      void queryClient.invalidateQueries({ queryKey: queryKeys.discover });
      showToast("Localisation mise à jour.", "success");
      onDone?.();
    },
    onError: (e) => {
      if (e instanceof PermissionDenied) {
        showToast("Localisation refusée. Vous pouvez l'activer plus tard dans les réglages.", "error");
        return;
      }
      showToast(errorMessage(e, "Impossible d'obtenir votre position."), "error");
    }
  });
}
