import { useCallback } from "react";
import { Alert, Platform } from "react-native";
import * as ImageManipulator from "expo-image-manipulator";
import * as ImagePicker from "expo-image-picker";
import type { LocalImage } from "../../api/endpoints";

const TARGET_WIDTH = 1080;

/**
 * Lets the user pick a photo, then resizes and re-encodes it to JPEG on the
 * device before upload (smaller uploads, no EXIF location). The API
 * re-validates and re-encodes again server-side.
 */
export function usePhotoPicker() {
  return useCallback(async (): Promise<LocalImage | null> => {
    if (Platform.OS !== "web") {
      const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
      if (!permission.granted) {
        Alert.alert("Accès aux photos refusé", "Autorisez l'accès à vos photos dans les réglages pour en ajouter.");
        return null;
      }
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
    const actions = asset.width > TARGET_WIDTH ? [{ resize: { width: TARGET_WIDTH } }] : [];
    const processed = await ImageManipulator.manipulateAsync(asset.uri, actions, {
      compress: 0.82,
      format: ImageManipulator.SaveFormat.JPEG
    });
    return { uri: processed.uri, mimeType: "image/jpeg" };
  }, []);
}
