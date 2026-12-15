import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";

const MAX_EDGE = 1440;

export type PickResult = { uri: string } | { error: string } | null;

/**
 * Lets the user pick a photo, then downsizes and re-encodes it to JPEG on the
 * device (bakes the orientation in, saves bandwidth). The server re-encodes
 * again and strips every metadata field.
 */
export async function pickAndCompressPhoto(): Promise<PickResult> {
  const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
  if (!permission.granted) {
    return { error: "Autorisez l'accès à vos photos pour en ajouter." };
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: true,
    aspect: [3, 4],
    quality: 1
  });
  if (result.canceled || result.assets.length === 0) {
    return null;
  }
  const asset = result.assets[0];
  try {
    const ctx = ImageManipulator.manipulate(asset.uri);
    const width = asset.width ?? 0;
    const height = asset.height ?? 0;
    if (Math.max(width, height) > MAX_EDGE) {
      ctx.resize(width >= height ? { width: MAX_EDGE } : { height: MAX_EDGE });
    }
    const rendered = await ctx.renderAsync();
    const saved = await rendered.saveAsync({ compress: 0.82, format: SaveFormat.JPEG });
    return { uri: saved.uri };
  } catch {
    // Fall back to the original file; the server validates and re-encodes it.
    return { uri: asset.uri };
  }
}
