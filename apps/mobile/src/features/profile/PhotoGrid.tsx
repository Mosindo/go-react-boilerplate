import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { errorMessage } from "../../api/client";
import { mediaUrl } from "../../api/config";
import type { Photo } from "../../api/types";
import { pickPhoto } from "../../lib/images";
import { useDeletePhoto, useReorderPhotos, useReplacePhoto, useUploadPhoto } from "../../state/profile";
import { useTheme } from "../../theme";
import { ActionSheet, Icon, Text, showToast } from "../../ui";

const SLOTS = 6;

/**
 * Editable 3x2 photo grid. The first photo is the main one. Tapping a photo
 * offers: set as main, replace, delete. Uploads are compressed on device.
 */
export function PhotoGrid({ photos }: { photos: Photo[] }) {
  const { colors, radii } = useTheme();
  const upload = useUploadPhoto();
  const replace = useReplacePhoto();
  const remove = useDeletePhoto();
  const reorder = useReorderPhotos();
  const [selected, setSelected] = useState<Photo | null>(null);
  const busy = upload.isPending || replace.isPending || remove.isPending || reorder.isPending;

  async function add() {
    try {
      const picked = await pickPhoto();
      if (!picked) return;
      await upload.mutateAsync(picked);
      showToast("Photo ajoutée", "success");
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  async function replaceSelected(photo: Photo) {
    try {
      const picked = await pickPhoto();
      if (!picked) return;
      await replace.mutateAsync({ photoId: photo.id, photo: picked });
      showToast("Photo remplacée", "success");
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  async function makeMain(photo: Photo) {
    const ids = [photo.id, ...photos.filter((p) => p.id !== photo.id).map((p) => p.id)];
    try {
      await reorder.mutateAsync(ids);
      showToast("Photo principale mise à jour", "success");
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  async function deletePhoto(photo: Photo) {
    try {
      await remove.mutateAsync(photo.id);
    } catch (e) {
      showToast(errorMessage(e), "error");
    }
  }

  const slots = Array.from({ length: SLOTS }, (_, i) => photos[i] ?? null);
  const firstEmpty = photos.length;

  return (
    <View>
      <View style={styles.grid}>
        {slots.map((photo, index) => (
          <View key={photo?.id ?? `empty-${index}`} style={styles.cell}>
            {photo ? (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel={index === 0 ? "Photo principale, options" : `Photo ${index + 1}, options`}
                onPress={() => setSelected(photo)}
                disabled={busy}
                style={[styles.tile, { borderRadius: radii.md, backgroundColor: colors.surfaceMuted }]}
                testID={`photo-slot-${index}`}
              >
                <Image source={{ uri: mediaUrl(photo.url) }} style={StyleSheet.absoluteFill} contentFit="cover" transition={150} />
                {index === 0 ? (
                  <View style={[styles.mainBadge, { backgroundColor: colors.accent }]}>
                    <Text variant="caption" tone="onAccent" weight="700">
                      Principale
                    </Text>
                  </View>
                ) : null}
                <View style={[styles.editBadge, { backgroundColor: colors.surface }]}>
                  <Icon name="ellipsis-horizontal" size={16} />
                </View>
              </Pressable>
            ) : (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Ajouter une photo"
                onPress={add}
                disabled={busy || index !== firstEmpty}
                style={[
                  styles.tile,
                  styles.empty,
                  {
                    borderRadius: radii.md,
                    borderColor: index === firstEmpty ? colors.accent : colors.border,
                    backgroundColor: colors.surface,
                    opacity: index === firstEmpty ? 1 : 0.5
                  }
                ]}
                testID={index === firstEmpty ? "photo-add" : undefined}
              >
                {busy && index === firstEmpty ? (
                  <ActivityIndicator color={colors.accent} />
                ) : (
                  <Icon name="add" size={28} color={index === firstEmpty ? colors.accent : colors.textSubtle} />
                )}
              </Pressable>
            )}
          </View>
        ))}
      </View>
      <Text variant="caption" tone="subtle" style={{ marginTop: 8 }}>
        Jusqu’à 6 photos. Les métadonnées (dont la position GPS) sont supprimées à l’envoi.
      </Text>
      <ActionSheet
        visible={selected !== null}
        onClose={() => setSelected(null)}
        title="Photo"
        actions={
          selected
            ? [
                ...(photos[0]?.id !== selected.id
                  ? [{ label: "Définir comme photo principale", onPress: () => void makeMain(selected) }]
                  : []),
                { label: "Remplacer", onPress: () => void replaceSelected(selected) },
                ...(photos.length > 1
                  ? [{ label: "Supprimer", destructive: true, onPress: () => void deletePhoto(selected), testID: "photo-delete" }]
                  : [])
              ]
            : []
        }
      />
    </View>
  );
}

const styles = StyleSheet.create({
  grid: { flexDirection: "row", flexWrap: "wrap", marginHorizontal: -5 },
  cell: { width: "33.333%", padding: 5 },
  tile: { aspectRatio: 4 / 5, overflow: "hidden", alignItems: "center", justifyContent: "center" },
  empty: { borderWidth: 1.5, borderStyle: "dashed" },
  mainBadge: { position: "absolute", left: 6, bottom: 6, paddingHorizontal: 8, paddingVertical: 2, borderRadius: 999 },
  editBadge: { position: "absolute", right: 6, top: 6, width: 26, height: 26, borderRadius: 13, alignItems: "center", justifyContent: "center" }
});
