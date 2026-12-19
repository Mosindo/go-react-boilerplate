import { Platform } from "react-native";
import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";
import type { UploadableImage } from "../api/profile";

export type PickResult = { image: UploadableImage } | { cancelled: true } | { error: string };

/**
 * Lets the user choose a photo, then resizes and re-encodes it as JPEG on the
 * device (bakes the orientation, drops metadata, saves bandwidth). The server
 * validates and re-encodes again; the client step is an optimisation only.
 */
export async function pickProfilePhoto(): Promise<PickResult> {
  if (Platform.OS !== "web") {
    const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permission.granted) {
      return { error: "Autorisez l'accès à vos photos dans les réglages pour en ajouter." };
    }
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: Platform.OS !== "web",
    aspect: [4, 5],
    quality: 1,
    exif: false
  });
  if (result.canceled || result.assets.length === 0) {
    return { cancelled: true };
  }
  const asset = result.assets[0];
  try {
    const context = ImageManipulator.manipulate(asset.uri);
    if (asset.width > 1440 || asset.height > 1440) {
      context.resize(asset.width >= asset.height ? { width: 1440 } : { height: 1440 });
    }
    const rendered = await context.renderAsync();
    const saved = await rendered.saveAsync({ compress: 0.82, format: SaveFormat.JPEG });
    const image: UploadableImage = { uri: saved.uri, mimeType: "image/jpeg", fileName: "photo.jpg" };
    if (Platform.OS === "web") {
      image.webFile = await (await fetch(saved.uri)).blob();
    }
    return { image };
  } catch {
    return { error: "Impossible de préparer cette image. Essayez-en une autre." };
  }
}
