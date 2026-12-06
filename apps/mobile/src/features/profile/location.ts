import * as Location from "expo-location";
import { profileApi } from "../../api/endpoints";

/**
 * Asks for foreground permission, reads a coarse position and sends it. The
 * server rounds it to ~1 km and only ever shows approximate distances.
 */
export async function shareApproximateLocation(): Promise<void> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (!permission.granted) {
    throw new Error("Autorisez la localisation pour voir des personnes près de chez vous.");
  }
  const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
  await profileApi.setLocation(position.coords.latitude, position.coords.longitude);
}
