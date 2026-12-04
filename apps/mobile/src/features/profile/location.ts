import * as Location from "expo-location";
import { saveLocation } from "../../api/profile";
import type { MyProfile } from "../../api/types";

export class LocationPermissionError extends Error {
  constructor() {
    super("Autorisez la localisation pour trouver des personnes près de chez vous.");
    this.name = "LocationPermissionError";
  }
}

/**
 * Asks for foreground permission only when the user taps the button, reads a
 * "balanced" (not high-accuracy) fix and sends it once. The server coarsens it
 * to a ~1 km grid; the exact position is never stored nor shown to others.
 */
export async function shareApproximateLocation(): Promise<MyProfile> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (permission.status !== "granted") {
    throw new LocationPermissionError();
  }
  const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
  let city = "";
  try {
    const [place] = await Location.reverseGeocodeAsync(position.coords);
    city = place?.city ?? place?.subregion ?? place?.region ?? "";
  } catch {
    // Reverse geocoding is optional (unavailable on web).
  }
  return saveLocation(position.coords.latitude, position.coords.longitude, city);
}
