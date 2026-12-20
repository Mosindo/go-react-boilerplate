import * as Location from "expo-location";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../api/client";
import { clearLocation, updateLocation } from "../api/profile";
import type { OwnProfile } from "../api/types";
import { showToast } from "../ui";
import { queryKeys } from "./queryClient";

async function shareApproximateLocation(): Promise<void> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (!permission.granted) {
    throw new Error("Autorisez la localisation pour voir les distances. Vous pouvez aussi continuer sans.");
  }
  const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
  await updateLocation(position.coords.latitude, position.coords.longitude);
}

export function useLocationActions() {
  const client = useQueryClient();
  const setHasLocation = (hasLocation: boolean) => {
    client.setQueryData<OwnProfile | null>(queryKeys.ownProfile, (profile) =>
      profile ? { ...profile, hasLocation } : profile
    );
    void client.invalidateQueries({ queryKey: queryKeys.discovery });
  };

  const share = useMutation({
    mutationFn: shareApproximateLocation,
    onSuccess: () => {
      setHasLocation(true);
      showToast("Position approximative mise à jour", "success");
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const remove = useMutation({
    mutationFn: clearLocation,
    onSuccess: () => {
      setHasLocation(false);
      showToast("Position supprimée", "success");
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  return { share, remove };
}
