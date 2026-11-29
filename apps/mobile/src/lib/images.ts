import { Platform } from "react-native";
import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";

const MAX_SIDE = 1440;

export type PickedPhoto = { uri: string; width: number; height: number };

/**
 * Opens the library, then downsizes and re-encodes to JPEG before upload to
 * save bandwidth. The server re-encodes again and strips all metadata.
 */
export async function pickPhoto(): Promise<PickedPhoto | null> {
  if (Platform.OS !== "web") {
    const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permission.granted) {
      throw new Error("Autorisez l'accès à vos photos dans les réglages pour ajouter une image.");
    }
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: Platform.OS !== "web",
    aspect: [4, 5],
    quality: 1,
    exif: false
  });
  if (result.canceled || result.assets.length === 0) return null;
  const asset = result.assets[0];
  return compress(asset.uri, asset.width, asset.height);
}

async function compress(uri: string, width: number, height: number): Promise<PickedPhoto> {
  const context = ImageManipulator.manipulate(uri);
  const longSide = Math.max(width, height);
  if (longSide > MAX_SIDE && width > 0 && height > 0) {
    if (width >= height) context.resize({ width: MAX_SIDE });
    else context.resize({ height: MAX_SIDE });
  }
  const rendered = await context.renderAsync();
  const saved = await rendered.saveAsync({ compress: 0.82, format: SaveFormat.JPEG });
  return { uri: saved.uri, width: saved.width, height: saved.height };
}

/** Builds the multipart body expected by POST/PUT /me/photos. */
export async function photoFormData(photo: PickedPhoto): Promise<FormData> {
  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(photo.uri)).blob();
    form.append("photo", blob, "photo.jpg");
  } else {
    // React Native's FormData accepts file descriptors with uri/name/type.
    form.append("photo", { uri: photo.uri, name: "photo.jpg", type: "image/jpeg" } as unknown as Blob);
  }
  return form;
}
