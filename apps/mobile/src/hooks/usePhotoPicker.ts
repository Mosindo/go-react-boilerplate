import { SaveFormat, manipulateAsync } from "expo-image-manipulator";
import * as ImagePicker from "expo-image-picker";
import { useState } from "react";
import { Platform } from "react-native";
import { errorMessage } from "../api/client";
import { photosApi } from "../api/endpoints";
import type { Photo } from "../api/types";
import { toast } from "../ui";

const MAX_EDGE = 1440;

/** Opens the library, resizes/compresses to JPEG and returns a multipart body. */
async function pickAsForm(): Promise<FormData | null> {
  const permission = await ImagePicker.requestMediaLibraryPermissionsAsync();
  if (!permission.granted && Platform.OS !== "web") {
    toast("Autorise l'accès à tes photos dans les réglages pour en ajouter.", "error");
    return null;
  }
  const result = await ImagePicker.launchImageLibraryAsync({
    mediaTypes: ["images"],
    allowsEditing: true,
    aspect: [3, 4],
    quality: 1,
    exif: false
  });
  if (result.canceled || !result.assets[0]) {
    return null;
  }
  const asset = result.assets[0];
  const longest = Math.max(asset.width ?? 0, asset.height ?? 0);
  const resize = longest > MAX_EDGE ? [{ resize: (asset.width ?? 0) >= (asset.height ?? 0) ? { width: MAX_EDGE } : { height: MAX_EDGE } }] : [];
  // Re-encoding bakes orientation and drops EXIF (including GPS) before upload.
  const processed = await manipulateAsync(asset.uri, resize, { compress: 0.8, format: SaveFormat.JPEG });

  const form = new FormData();
  if (Platform.OS === "web") {
    const blob = await (await fetch(processed.uri)).blob();
    form.append("photo", blob, "photo.jpg");
  } else {
    // React Native's FormData accepts file descriptors of this shape.
    form.append("photo", { uri: processed.uri, name: "photo.jpg", type: "image/jpeg" } as unknown as Blob);
  }
  return form;
}

export function usePhotoPicker(onPhotos: (photos: Photo[]) => void) {
  const [busy, setBusy] = useState(false);

  const run = async (send: (form: FormData) => Promise<{ photos: Photo[] }>) => {
    if (busy) return;
    try {
      const form = await pickAsForm();
      if (!form) return;
      setBusy(true);
      const res = await send(form);
      onPhotos(res.photos);
    } catch (error) {
      toast(errorMessage(error, "Impossible d'envoyer la photo."), "error");
    } finally {
      setBusy(false);
    }
  };

  return {
    busy,
    add: () => run(photosApi.upload),
    replace: (photoId: string) => run((form) => photosApi.replace(photoId, form))
  };
}
