import * as Location from "expo-location";

export class LocationPermissionError extends Error {}

/**
 * Asks for foreground permission and returns a coarse position. Balanced
 * accuracy is enough: the server rounds to about 1 km anyway.
 */
export async function getApproximatePosition(): Promise<{ latitude: number; longitude: number }> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (!permission.granted) {
    throw new LocationPermissionError(
      "Autorisez la localisation pour découvrir des profils près de chez vous. Seule une distance approximative est montrée aux autres."
    );
  }
  const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
  return { latitude: position.coords.latitude, longitude: position.coords.longitude };
}
