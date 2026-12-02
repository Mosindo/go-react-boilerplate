import * as Location from "expo-location";
import { profileApi } from "../../api/lueur";

/**
 * Asks for foreground location only when the member chooses to share it, then sends a
 * position already rounded to ~1 km: the exact GPS fix never leaves the device.
 */
export async function shareApproximateLocation(): Promise<void> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (!permission.granted) {
    throw new Error("Localisation refusée. Vous pouvez l'activer plus tard dans les réglages.");
  }
  const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
  const round = (v: number) => Math.round(v * 100) / 100;
  await profileApi.updateLocation(round(position.coords.latitude), round(position.coords.longitude));
}
