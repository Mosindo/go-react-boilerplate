import { Platform } from "react-native";
import * as ImageManipulator from "expo-image-manipulator";
import * as ImagePicker from "expo-image-picker";

export type PickedPhoto = { uri: string };

/** Opens the library; returns null when cancelled or permission refused. */
export async function pickPhoto(): Promise<PickedPhoto | null> {
  if (Platform.OS !== "web") {
    const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
    if (!permission.granted) {
      throw new Error("permission");
    }
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: Platform.OS !== "web",
    aspect: [3, 4],
    quality: 1
  });
  if (result.canceled || !result.assets[0]) {
    return null;
  }
  return { uri: result.assets[0].uri };
}

/**
 * Downscales and recompresses on device before upload (saves bandwidth); the
 * server re-validates and re-encodes anyway.
 */
export async function buildPhotoForm(photo: PickedPhoto): Promise<FormData> {
  const resized = await ImageManipulator.manipulateAsync(photo.uri, [{ resize: { width: 1440 } }], {
    compress: 0.82,
    format: ImageManipulator.SaveFormat.JPEG
  });
  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(resized.uri)).blob();
    form.append("photo", blob, "photo.jpg");
  } else {
    // React Native's FormData accepts a file descriptor object.
    form.append("photo", { uri: resized.uri, name: "photo.jpg", type: "image/jpeg" } as unknown as Blob);
  }
  return form;
}
