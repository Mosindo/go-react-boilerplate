import { Platform } from "react-native";
import * as ImageManipulator from "expo-image-manipulator";
import * as ImagePicker from "expo-image-picker";
import type { UploadFile } from "../../api/endpoints";

const MAX_SIDE = 1440;

/**
 * Lets the member pick a photo, then downsizes and re-encodes it to JPEG on the
 * device (bakes in orientation, strips metadata, saves bandwidth). The server
 * still validates and re-encodes everything: the client is never trusted.
 */
export async function pickPhoto(): Promise<UploadFile | null> {
  if (Platform.OS !== "web") {
    const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permission.granted) {
      throw new Error("Autorisez l'accès à vos photos dans les réglages pour en ajouter.");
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
    return null;
  }
  const asset = result.assets[0];
  const resize =
    asset.width && asset.height
      ? asset.width >= asset.height
        ? { width: Math.min(asset.width, MAX_SIDE) }
        : { height: Math.min(asset.height, MAX_SIDE) }
      : { width: MAX_SIDE };
  const compressed = await ImageManipulator.manipulateAsync(asset.uri, [{ resize }], {
    compress: 0.82,
    format: ImageManipulator.SaveFormat.JPEG
  });
  const file: UploadFile = { uri: compressed.uri, name: "photo.jpg", type: "image/jpeg" };
  if (Platform.OS === "web") {
    file.webBlob = await (await fetch(compressed.uri)).blob();
  }
  return file;
}
