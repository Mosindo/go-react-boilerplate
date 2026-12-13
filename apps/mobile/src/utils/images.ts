import * as ImagePicker from "expo-image-picker";
import { ImageManipulator, SaveFormat } from "expo-image-manipulator";
import { Platform } from "react-native";

const MAX_WIDTH = 1440;

export type PickResult = { kind: "ok"; form: FormData } | { kind: "cancelled" } | { kind: "denied" };

/**
 * Lets the user pick a photo, crops it to a 4:5 portrait, downsizes and
 * compresses it on the device (saves bandwidth; the server re-encodes and
 * strips metadata anyway) and returns a multipart body ready to upload.
 */
export async function pickPhoto(): Promise<PickResult> {
  if (Platform.OS !== "web") {
    const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permission.granted) {
      return { kind: "denied" };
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
    return { kind: "cancelled" };
  }
  const asset = result.assets[0];

  const context = ImageManipulator.manipulate(asset.uri);
  if (asset.width > MAX_WIDTH) {
    context.resize({ width: MAX_WIDTH });
  }
  const rendered = await context.renderAsync();
  const saved = await rendered.saveAsync({ compress: 0.82, format: SaveFormat.JPEG });

  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(saved.uri)).blob();
    form.append("photo", blob, "photo.jpg");
  } else {
    // React Native's FormData accepts file descriptors.
    form.append("photo", { uri: saved.uri, name: "photo.jpg", type: "image/jpeg" } as unknown as Blob);
  }
  return { kind: "ok", form };
}
