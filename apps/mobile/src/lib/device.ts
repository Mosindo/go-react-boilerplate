import * as ImageManipulator from "expo-image-manipulator";
import * as ImagePicker from "expo-image-picker";
import * as Location from "expo-location";
import type { LocalImage } from "../api/profile";

const MAX_WIDTH = 1440;

/**
 * Lets the user pick a photo, crops to a portrait ratio and compresses it on
 * the device before upload (saves bandwidth; the server re-validates anyway).
 */
export async function pickPhoto(): Promise<LocalImage | null> {
  const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
  if (!permission.granted) {
    throw new Error("Allow access to your photos to add pictures.");
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: true,
    aspect: [4, 5],
    quality: 1
  });
  if (result.canceled || result.assets.length === 0) {
    return null;
  }
  const asset = result.assets[0];
  const actions = asset.width > MAX_WIDTH ? [{ resize: { width: MAX_WIDTH } }] : [];
  const compressed = await ImageManipulator.manipulateAsync(asset.uri, actions, {
    compress: 0.8,
    format: ImageManipulator.SaveFormat.JPEG
  });
  return { uri: compressed.uri, mimeType: "image/jpeg" };
}

/**
 * Reads a coarse position, only when the user asks for it. The API snaps it to
 * a ~1 km grid and never shares it; others only see an approximate distance.
 */
export async function currentCoarseLocation(): Promise<{ latitude: number; longitude: number }> {
  const permission = await Location.requestForegroundPermissionsAsync();
  if (!permission.granted) {
    throw new Error("Location permission was denied. You can still enter your city manually.");
  }
  const position = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Low });
  return { latitude: position.coords.latitude, longitude: position.coords.longitude };
}
