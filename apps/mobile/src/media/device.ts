import * as ImagePicker from "expo-image-picker";
import * as ImageManipulator from "expo-image-manipulator";
import * as Location from "expo-location";

const MAX_WIDTH = 1200;

/**
 * Lets the user pick a photo, crops it to a 4:5 portrait when the platform
 * supports it, then resizes and re-encodes it as JPEG on device (which also
 * applies the EXIF orientation) to keep uploads small.
 */
export async function pickPhoto(): Promise<string | null> {
  const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
  if (!permission.granted && permission.accessPrivileges !== "limited") {
    throw new Error("Autorisez l'accès à vos photos dans les réglages pour en ajouter.");
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: true,
    aspect: [4, 5],
    quality: 1
  });
  if (result.canceled || result.assets.length === 0) {
    return null;
  }
  const asset = result.assets[0];
  const actions = asset.width > MAX_WIDTH ? [{ resize: { width: MAX_WIDTH } }] : [];
  const output = await ImageManipulator.manipulateAsync(asset.uri, actions, {
    compress: 0.82,
    format: ImageManipulator.SaveFormat.JPEG
  });
  return output.uri;
}

/**
 * Asks for foreground location only when the user explicitly requests it,
 * with balanced (not precise) accuracy. The API snaps it to ~1 km anyway.
 */
export async function getApproximatePosition(): Promise<{ latitude: number; longitude: number }> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (!permission.granted) {
    throw new Error("Localisation refusée. Vous pouvez l'activer plus tard depuis les réglages.");
  }
  const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
  return { latitude: position.coords.latitude, longitude: position.coords.longitude };
}
