import * as ImageManipulator from "expo-image-manipulator";
import * as ImagePicker from "expo-image-picker";
import { Platform } from "react-native";
import type { UploadableImage } from "../api/endpoints";

export type PickResult = { image: UploadableImage } | { cancelled: true } | { denied: true };

/**
 * Lets the member pick a photo, then resizes it to 1440px and re-encodes it
 * as JPEG on the device: uploads stay small and the original EXIF metadata
 * (including GPS position) never leaves the phone. The API re-encodes again.
 */
export async function pickPhoto(): Promise<PickResult> {
  if (Platform.OS !== "web") {
    const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permission.granted) {
      return { denied: true };
    }
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: true,
    aspect: [4, 5],
    quality: 1,
    exif: false
  });
  if (result.canceled || !result.assets[0]) {
    return { cancelled: true };
  }
  const asset = result.assets[0];
  const resize = asset.width >= asset.height ? { width: Math.min(asset.width, 1440) } : { height: Math.min(asset.height, 1440) };
  const output = await ImageManipulator.manipulateAsync(asset.uri, [{ resize }], {
    compress: 0.82,
    format: ImageManipulator.SaveFormat.JPEG
  });

  if (Platform.OS === "web") {
    const blob = await (await fetch(output.uri)).blob();
    return { image: { uri: output.uri, mimeType: "image/jpeg", name: "photo.jpg", file: blob } };
  }
  return { image: { uri: output.uri, mimeType: "image/jpeg", name: "photo.jpg" } };
}
