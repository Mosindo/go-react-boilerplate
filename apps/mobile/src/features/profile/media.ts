import { Platform } from "react-native";
import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";
import * as Location from "expo-location";
import { profileApi } from "../../api/endpoints";
import { roundCoordinate } from "../../lib/validation";

/**
 * Lets the member pick a photo, then resizes and compresses it on the device
 * (max 1440 px, JPEG 80%) before upload to save bandwidth. The server
 * re-validates and re-encodes everything anyway.
 * Returns null when the member cancels; throws a readable Error otherwise.
 */
export async function pickPhoto(): Promise<string | null> {
  if (Platform.OS !== "web") {
    const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permission.granted) {
      throw new Error("Autorisez l'accès à vos photos dans les réglages pour en ajouter.");
    }
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: true,
    aspect: [3, 4],
    quality: 1
  });
  if (result.canceled || !result.assets[0]) {
    return null;
  }
  const asset = result.assets[0];
  const context = ImageManipulator.manipulate(asset.uri);
  if ((asset.width ?? 0) > 1440 || (asset.height ?? 0) > 1440) {
    if ((asset.width ?? 0) >= (asset.height ?? 0)) {
      context.resize({ width: 1440 });
    } else {
      context.resize({ height: 1440 });
    }
  }
  const rendered = await context.renderAsync();
  const saved = await rendered.saveAsync({ compress: 0.8, format: SaveFormat.JPEG });
  return saved.uri;
}

/**
 * Asks for the foreground location once, rounds it to ~1 km on the device and
 * sends it. Only the approximate distance is ever shown to other members.
 */
export async function shareApproximateLocation(): Promise<{ city?: string }> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (!permission.granted) {
    throw new Error("Localisation refusée. Vous pouvez l'activer plus tard dans les réglages.");
  }
  const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
  const latitude = roundCoordinate(position.coords.latitude);
  const longitude = roundCoordinate(position.coords.longitude);
  let city: string | undefined;
  if (Platform.OS !== "web") {
    try {
      const [place] = await Location.reverseGeocodeAsync({ latitude, longitude });
      city = place?.city ?? place?.subregion ?? undefined;
    } catch {
      city = undefined;
    }
  }
  await profileApi.setLocation(latitude, longitude, city?.slice(0, 80));
  return { city };
}
