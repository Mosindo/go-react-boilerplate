import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";
import type { LocalImage } from "../api/profile";

const MAX_SIDE = 1600;

export type PickResult = { image: LocalImage } | { cancelled: true } | { error: string };

async function compress(asset: ImagePicker.ImagePickerAsset): Promise<LocalImage> {
  try {
    const context = ImageManipulator.manipulate(asset.uri);
    if (asset.width > MAX_SIDE || asset.height > MAX_SIDE) {
      context.resize(asset.width >= asset.height ? { width: MAX_SIDE } : { height: MAX_SIDE });
    }
    const rendered = await context.renderAsync();
    const saved = await rendered.saveAsync({ compress: 0.8, format: SaveFormat.JPEG });
    return { uri: saved.uri, mimeType: "image/jpeg", fileName: "photo.jpg" };
  } catch {
    // Fall back to the original file; the server validates and re-encodes it anyway.
    const mimeType = asset.mimeType ?? "image/jpeg";
    return { uri: asset.uri, mimeType, fileName: mimeType === "image/png" ? "photo.png" : "photo.jpg" };
  }
}

/** Opens the library (a file chooser on web), then resizes/compresses to JPEG before upload. */
export async function pickProfileImage(): Promise<PickResult> {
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
  if (result.canceled || result.assets.length === 0) {
    return { cancelled: true };
  }
  return { image: await compress(result.assets[0]) };
}
