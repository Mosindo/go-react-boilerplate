import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";

const MAX_SIDE = 1440;

/**
 * Lets the member pick a photo, then resizes and re-encodes it as JPEG on the
 * device (smaller uploads, EXIF orientation baked in). The server re-encodes
 * again and strips all metadata.
 */
export async function pickAndCompressPhoto(): Promise<string | null> {
  const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
  if (!permission.granted) {
    throw new Error("Autorisez l'accès à vos photos pour en ajouter.");
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: true,
    aspect: [4, 5],
    quality: 1,
    exif: false
  });
  if (result.canceled || result.assets.length === 0) {
    return null;
  }
  const asset = result.assets[0];
  const width = asset.width || MAX_SIDE;
  const height = asset.height || MAX_SIDE;
  const scale = Math.min(1, MAX_SIDE / Math.max(width, height));

  const context = ImageManipulator.manipulate(asset.uri);
  if (scale < 1) {
    context.resize({ width: Math.round(width * scale), height: Math.round(height * scale) });
  }
  const rendered = await context.renderAsync();
  const saved = await rendered.saveAsync({ compress: 0.82, format: SaveFormat.JPEG });
  return saved.uri;
}
