import * as Location from "expo-location";
import { setLocation } from "../../api/profile";

/**
 * Asks for foreground location only when the member chooses to, reads a
 * coarse ("balanced") position and sends it. The server rounds it further
 * (~1 km) and never shares it: other members only see a blurred distance.
 */
export async function shareApproximateLocation(): Promise<void> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (permission.status !== Location.PermissionStatus.GRANTED) {
    throw new Error("Localisation refusée. Vous pouvez l'activer plus tard dans les réglages.");
  }
  const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
  await setLocation(position.coords.latitude, position.coords.longitude);
}
