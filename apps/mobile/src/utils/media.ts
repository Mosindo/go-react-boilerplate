import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";
import * as Location from "expo-location";
import type { LocalImage } from "../api/profile";

const MAX_WIDTH = 1440;

export type PickResult = { image: LocalImage } | { cancelled: true } | { error: string };

/**
 * Lets the user pick a photo, then resizes and re-compresses it on device
 * (saves bandwidth; the server re-encodes again and strips metadata).
 */
export async function pickPhoto(): Promise<PickResult> {
  const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
  if (!permission.granted) {
    return { error: "Autorisez l'accès à vos photos dans les réglages pour en ajouter." };
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: true,
    aspect: [4, 5],
    quality: 1,
    exif: false
  });
  if (result.canceled || result.assets.length === 0) return { cancelled: true };
  const asset = result.assets[0];
  try {
    const context = ImageManipulator.manipulate(asset.uri);
    if (asset.width > MAX_WIDTH) context.resize({ width: MAX_WIDTH });
    const rendered = await context.renderAsync();
    const saved = await rendered.saveAsync({ compress: 0.82, format: SaveFormat.JPEG });
    return { image: { uri: saved.uri, mimeType: "image/jpeg", fileName: "photo.jpg" } };
  } catch {
    // Fall back to the original file; the server still validates it.
    return { image: { uri: asset.uri, mimeType: asset.mimeType ?? "image/jpeg", fileName: asset.fileName ?? "photo.jpg" } };
  }
}

export type LocateResult = { latitude: number; longitude: number } | { error: string };

/**
 * Reads a coarse position (balanced accuracy is enough: the API snaps it to
 * a ~1 km grid anyway). Only requested when the user taps "share location".
 */
export async function locate(): Promise<LocateResult> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (!permission.granted) {
    return { error: "Braise a besoin de votre position approximative pour vous proposer des personnes proches." };
  }
  try {
    const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
    return { latitude: position.coords.latitude, longitude: position.coords.longitude };
  } catch {
    return { error: "Position indisponible. Vérifiez que la localisation est activée." };
  }
}
