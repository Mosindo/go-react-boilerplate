import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { deletePhoto, reorderPhotos, uploadPhoto } from "../../api/profile";
import type { Photo } from "../../api/types";
import { useTheme } from "../../theme";
import { Button, Dialog, RemoteImage, Text, useToast } from "../../ui";
import { setCachedPhotos } from "./hooks";
import { buildPhotoForm, pickPhoto } from "./photoUpload";

const MAX_PHOTOS = 6;

type PhotoManagerProps = { photos: Photo[] };

/**
 * Grid of up to 6 photos. The first one is the main photo. Each photo can be
 * made main, replaced or deleted (the last one cannot be removed).
 */
export function PhotoManager({ photos }: PhotoManagerProps) {
  const { colors, radii } = useTheme();
  const toast = useToast();
  const queryClient = useQueryClient();
  const [busy, setBusy] = useState<string | null>(null);
  const [selected, setSelected] = useState<Photo | null>(null);

  const run = async (key: string, task: () => Promise<Photo[] | null>) => {
    setBusy(key);
    try {
      const next = await task();
      if (next) {
        setCachedPhotos(queryClient, next);
      }
    } catch (error) {
      toast.show(
        error instanceof Error && error.message === "permission"
          ? "Autorisez l'accès à vos photos dans les réglages."
          : errorMessage(error, "Impossible d'envoyer la photo."),
        "error"
      );
    } finally {
      setBusy(null);
    }
  };

  const add = () =>
    run("add", async () => {
      const picked = await pickPhoto();
      return picked ? uploadPhoto(await buildPhotoForm(picked)) : null;
    });

  const replace = (photo: Photo) =>
    run(photo.id, async () => {
      setSelected(null);
      const picked = await pickPhoto();
      return picked ? uploadPhoto(await buildPhotoForm(picked), photo.id) : null;
    });

  const remove = (photo: Photo) =>
    run(photo.id, async () => {
      setSelected(null);
      return deletePhoto(photo.id);
    });

  const makeMain = (photo: Photo) =>
    run(photo.id, async () => {
      setSelected(null);
      const ordered = [photo.id, ...photos.filter((p) => p.id !== photo.id).map((p) => p.id)];
      return reorderPhotos(ordered);
    });

  const slots = Array.from({ length: MAX_PHOTOS }, (_, i) => photos[i] ?? null);

  return (
    <View style={styles.grid}>
      {slots.map((photo, index) => {
        const isAddSlot = !photo && index === photos.length;
        return (
          <Pressable
            key={photo?.id ?? `slot-${index}`}
            accessibilityRole="button"
            accessibilityLabel={photo ? `Photo ${index + 1}${index === 0 ? ", principale" : ""}` : "Ajouter une photo"}
            disabled={!!busy || (!photo && !isAddSlot)}
            onPress={() => (photo ? setSelected(photo) : add())}
            testID={isAddSlot ? "add-photo" : undefined}
            style={[
              styles.slot,
              { borderRadius: radii.md, borderColor: colors.border, backgroundColor: colors.surfaceMuted },
              !photo ? styles.dashed : null
            ]}
          >
            {photo ? <RemoteImage uri={photo.url} style={StyleSheet.absoluteFill} /> : null}
            {busy && (busy === photo?.id || (busy === "add" && isAddSlot)) ? (
              <ActivityIndicator color={colors.primary} />
            ) : isAddSlot ? (
              <Ionicons name="add-circle" size={34} color={colors.primary} />
            ) : null}
            {index === 0 && photo ? (
              <View style={[styles.mainTag, { backgroundColor: colors.primary }]}>
                <Text variant="caption" weight="700" style={{ color: colors.primaryText }}>
                  Principale
                </Text>
              </View>
            ) : null}
          </Pressable>
        );
      })}

      <Dialog visible={!!selected} title="Photo" onClose={() => setSelected(null)}>
        {selected && photos[0]?.id !== selected.id ? (
          <Button
            label="Définir comme principale"
            icon="star-outline"
            variant="secondary"
            onPress={() => makeMain(selected)}
          />
        ) : null}
        {selected ? (
          <Button label="Remplacer" icon="swap-horizontal" variant="secondary" onPress={() => replace(selected)} />
        ) : null}
        {selected && photos.length > 1 ? (
          <Button label="Supprimer" icon="trash-outline" variant="danger" onPress={() => remove(selected)} />
        ) : (
          <Text variant="caption" tone="muted" align="center">
            Votre profil doit garder au moins une photo.
          </Text>
        )}
      </Dialog>
    </View>
  );
}

const styles = StyleSheet.create({
  grid: { flexDirection: "row", flexWrap: "wrap", gap: 10 },
  slot: {
    width: "31%",
    aspectRatio: 3 / 4,
    borderWidth: 1,
    alignItems: "center",
    justifyContent: "center",
    overflow: "hidden"
  },
  dashed: { borderStyle: "dashed", borderWidth: 1.5 },
  mainTag: { position: "absolute", left: 6, bottom: 6, paddingHorizontal: 8, paddingVertical: 2, borderRadius: 999 }
});
