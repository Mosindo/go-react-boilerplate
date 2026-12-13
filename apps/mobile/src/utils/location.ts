import * as Location from "expo-location";

export type LocationResult =
  { kind: "ok"; latitude: number; longitude: number; city?: string } | { kind: "denied" } | { kind: "unavailable" };

/**
 * Asks for foreground location only when the user taps the button, reads a
 * coarse position and rounds it locally before it leaves the device. The
 * server rounds again (~1 km) and never stores the exact position.
 */
export async function getApproximateLocation(): Promise<LocationResult> {
  try {
    const permission = await Location.requestForegroundPermissionsAsync();
    if (!permission.granted) {
      return { kind: "denied" };
    }
    const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
    const latitude = Math.round(position.coords.latitude * 100) / 100;
    const longitude = Math.round(position.coords.longitude * 100) / 100;
    let city: string | undefined;
    try {
      const places = await Location.reverseGeocodeAsync({ latitude, longitude });
      city = places[0]?.city ?? places[0]?.subregion ?? undefined;
    } catch {
      city = undefined;
    }
    return { kind: "ok", latitude, longitude, city: city ?? undefined };
  } catch {
    return { kind: "unavailable" };
  }
}
