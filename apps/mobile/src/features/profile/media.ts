import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";

const MAX_SIDE = 1440;

/**
 * Lets the member pick a photo, then downsizes and re-compresses it on the
 * device before upload (saves bandwidth; the server re-encodes anyway).
 * Returns null when cancelled.
 */
export async function pickCompressedPhoto(): Promise<string | null> {
  const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
  if (!permission.granted && permission.accessPrivileges !== "limited") {
    throw new Error("Autorisez l'accès à vos photos dans les réglages pour en ajouter.");
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: true,
    aspect: [3, 4],
    quality: 1,
    exif: false
  });
  if (result.canceled || result.assets.length === 0) {
    return null;
  }
  const asset = result.assets[0];
  const context = ImageManipulator.manipulate(asset.uri);
  if (asset.width > MAX_SIDE || asset.height > MAX_SIDE) {
    if (asset.width >= asset.height) {
      context.resize({ width: MAX_SIDE });
    } else {
      context.resize({ height: MAX_SIDE });
    }
  }
  const image = await context.renderAsync();
  const saved = await image.saveAsync({ compress: 0.82, format: SaveFormat.JPEG });
  return saved.uri;
}
