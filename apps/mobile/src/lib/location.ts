import * as Location from "expo-location";

export type CoarseLocation = { latitude: number; longitude: number };

/**
 * Asks for the location only when the member opts in, with low accuracy, and
 * rounds it to ~1 km before it ever leaves the device.
 */
export async function getCoarseLocation(): Promise<CoarseLocation | "denied" | "unavailable"> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (!permission.granted) {
    return "denied";
  }
  try {
    const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
    return {
      latitude: Math.round(position.coords.latitude * 100) / 100,
      longitude: Math.round(position.coords.longitude * 100) / 100
    };
  } catch {
    return "unavailable";
  }
}
