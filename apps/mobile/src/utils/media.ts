import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";
import * as Location from "expo-location";
import type { LocalImage } from "../api/endpoints";

const MAX_SIDE = 1440;

/**
 * Opens the photo library and returns a compressed JPEG (max 1440 px). The
 * server re-encodes anyway; compressing here saves upload bandwidth.
 */
export async function pickPhoto(): Promise<LocalImage | null> {
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: true,
    aspect: [3, 4],
    quality: 0.9
  });
  if (result.canceled || result.assets.length === 0) {
    return null;
  }
  const asset = result.assets[0];
  try {
    const context = ImageManipulator.manipulate(asset.uri);
    if (asset.width > MAX_SIDE || asset.height > MAX_SIDE) {
      context.resize(asset.width >= asset.height ? { width: MAX_SIDE } : { height: MAX_SIDE });
    }
    const rendered = await context.renderAsync();
    const saved = await rendered.saveAsync({ compress: 0.82, format: SaveFormat.JPEG });
    return { uri: saved.uri, mimeType: "image/jpeg", fileName: "photo.jpg" };
  } catch {
    return { uri: asset.uri, mimeType: asset.mimeType ?? "image/jpeg", fileName: asset.fileName ?? "photo.jpg" };
  }
}

export type CoarsePosition = { latitude: number; longitude: number };

/**
 * Asks for foreground location once and returns a low-accuracy fix. The API
 * rounds it to ~1 km before storing; the exact value is never kept.
 */
export async function getCoarsePosition(): Promise<CoarsePosition | { error: string }> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (permission.status !== "granted") {
    return { error: "Autorisez la localisation pour voir les personnes proches de vous." };
  }
  try {
    const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
    return { latitude: position.coords.latitude, longitude: position.coords.longitude };
  } catch {
    return { error: "Position indisponible pour le moment." };
  }
}
