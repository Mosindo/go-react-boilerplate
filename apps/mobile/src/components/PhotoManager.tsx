import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View, useWindowDimensions } from "react-native";
import { Image } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../api/client";
import { deletePhoto, reorderPhotos, replacePhoto, uploadPhoto, type LocalImage } from "../api/profile";
import type { OwnProfile, Photo } from "../api/types";
import { queryKeys } from "../hooks/queryClient";
import { useTheme } from "../theme";
import { Button, Dialog, Text, showToast } from "../ui";
import { pickProfileImage } from "../utils/pickImage";
import { MAX_PHOTOS } from "../utils/validation";

type Props = { photos: Photo[] };

function sortPhotos(photos: Photo[]): Photo[] {
  return [...photos].sort((a, b) => a.position - b.position);
}

export function PhotoManager({ photos }: Props) {
  const theme = useTheme();
  const client = useQueryClient();
  const { width } = useWindowDimensions();
  const [selected, setSelected] = useState<Photo | null>(null);
  const ordered = sortPhotos(photos);
  const slotWidth = (Math.min(width, 560) - 40 - 2 * 10) / 3;

  const setPhotos = (next: Photo[]) => {
    client.setQueryData<OwnProfile | null>(queryKeys.ownProfile, (profile) =>
      profile ? { ...profile, photos: sortPhotos(next), isComplete: next.length > 0 && profile.isComplete } : profile
    );
    void client.invalidateQueries({ queryKey: queryKeys.ownProfile });
    void client.invalidateQueries({ queryKey: queryKeys.me });
  };

  const upload = useMutation({
    mutationFn: (image: LocalImage) => uploadPhoto(image),
    onSuccess: (photo) => {
      setPhotos([...ordered, photo]);
      showToast("Photo ajoutée", "success");
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const replace = useMutation({
    mutationFn: ({ photoId, image }: { photoId: string; image: LocalImage }) => replacePhoto(photoId, image),
    onSuccess: (photo) => {
      setPhotos(ordered.map((item) => (item.id === photo.id ? photo : item)));
      showToast("Photo remplacée", "success");
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const remove = useMutation({
    mutationFn: (photoId: string) => deletePhoto(photoId),
    onSuccess: (_, photoId) => {
      setPhotos(ordered.filter((item) => item.id !== photoId).map((item, index) => ({ ...item, position: index })));
      showToast("Photo supprimée", "success");
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const reorder = useMutation({
    mutationFn: (ids: string[]) => reorderPhotos(ids),
    onSuccess: (next) => setPhotos(next),
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const busy = upload.isPending || replace.isPending || remove.isPending || reorder.isPending;

  const pick = async (onImage: (image: LocalImage) => void) => {
    const result = await pickProfileImage();
    if ("error" in result) {
      showToast(result.error, "error");
    } else if ("image" in result) {
      onImage(result.image);
    }
  };

  const move = (photo: Photo, delta: number) => {
    const index = ordered.findIndex((item) => item.id === photo.id);
    const target = index + delta;
    if (index < 0 || target < 0 || target >= ordered.length) return;
    const ids = ordered.map((item) => item.id);
    [ids[index], ids[target]] = [ids[target], ids[index]];
    reorder.mutate(ids);
  };

  const makeMain = (photo: Photo) => {
    reorder.mutate([photo.id, ...ordered.filter((item) => item.id !== photo.id).map((item) => item.id)]);
  };

  const slots = Array.from({ length: MAX_PHOTOS }, (_, index) => ordered[index] ?? null);
  const firstEmpty = slots.findIndex((slot) => slot === null);
  const selectedIndex = selected ? ordered.findIndex((item) => item.id === selected.id) : -1;

  return (
    <View style={styles.wrap}>
      <View style={styles.grid}>
        {slots.map((photo, index) => {
          const slotStyle = {
            width: slotWidth,
            height: slotWidth * 1.25,
            borderRadius: theme.radii.md,
            backgroundColor: theme.colors.surfaceMuted,
            borderColor: theme.colors.border
          };
          if (!photo) {
            const isNext = index === firstEmpty;
            return (
              <Pressable
                accessibilityLabel="Ajouter une photo"
                accessibilityRole="button"
                disabled={busy || !isNext}
                key={`empty-${index}`}
                onPress={() => pick((image) => upload.mutate(image))}
                style={[styles.slot, styles.empty, slotStyle, { opacity: isNext ? 1 : 0.5 }]}
                testID={isNext ? "photo-add" : undefined}
              >
                {isNext && upload.isPending ? (
                  <ActivityIndicator color={theme.colors.accent} />
                ) : (
                  <Ionicons color={theme.colors.accent} name="add-circle" size={30} />
                )}
              </Pressable>
            );
          }
          return (
            <Pressable
              accessibilityHint="Ouvre les options de la photo"
              accessibilityLabel={index === 0 ? "Photo principale" : `Photo ${index + 1}`}
              accessibilityRole="button"
              disabled={busy}
              key={photo.id}
              onPress={() => setSelected(photo)}
              style={[styles.slot, slotStyle]}
              testID={`photo-slot-${index}`}
            >
              <Image cachePolicy="memory-disk" contentFit="cover" source={{ uri: photo.url }} style={styles.image} />
              {index === 0 ? (
                <View style={[styles.mainBadge, { backgroundColor: theme.colors.accent }]}>
                  <Text style={{ color: theme.colors.onAccent }} variant="caption">
                    Principale
                  </Text>
                </View>
              ) : null}
            </Pressable>
          );
        })}
      </View>
      <Text color="textMuted" variant="caption">
        {ordered.length}/{MAX_PHOTOS} photos · JPEG ou PNG · touchez une photo pour la gérer. Les métadonnées (dont la
        position GPS) sont supprimées à l&apos;envoi.
      </Text>

      <Dialog onClose={() => setSelected(null)} title="Gérer la photo" visible={selected !== null}>
        {selected ? (
          <View style={styles.actions}>
            {selectedIndex > 0 ? (
              <Button
                icon="star-outline"
                label="Définir comme principale"
                onPress={() => {
                  makeMain(selected);
                  setSelected(null);
                }}
                variant="secondary"
              />
            ) : null}
            <View style={styles.row}>
              <Button
                disabled={selectedIndex <= 0}
                icon="arrow-back"
                label="Avancer"
                onPress={() => {
                  move(selected, -1);
                  setSelected(null);
                }}
                style={styles.flex}
                variant="secondary"
              />
              <Button
                disabled={selectedIndex >= ordered.length - 1}
                icon="arrow-forward"
                label="Reculer"
                onPress={() => {
                  move(selected, 1);
                  setSelected(null);
                }}
                style={styles.flex}
                variant="secondary"
              />
            </View>
            <Button
              icon="swap-horizontal"
              label="Remplacer"
              onPress={() => {
                const target = selected;
                setSelected(null);
                void pick((image) => replace.mutate({ photoId: target.id, image }));
              }}
              variant="secondary"
            />
            {ordered.length === 1 ? (
              <Text color="textMuted" variant="caption">
                Il faut au moins une photo : remplacez-la plutôt que de la supprimer.
              </Text>
            ) : null}
            <Button
              disabled={ordered.length === 1}
              icon="trash-outline"
              label="Supprimer"
              onPress={() => {
                remove.mutate(selected.id);
                setSelected(null);
              }}
              variant="danger"
            />
          </View>
        ) : null}
      </Dialog>
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: 12 },
  grid: { flexDirection: "row", flexWrap: "wrap", gap: 10 },
  slot: { overflow: "hidden", borderWidth: 1 },
  empty: { alignItems: "center", justifyContent: "center", borderStyle: "dashed" },
  image: { width: "100%", height: "100%" },
  mainBadge: { position: "absolute", left: 6, bottom: 6, paddingHorizontal: 8, paddingVertical: 2, borderRadius: 999 },
  actions: { gap: 10 },
  row: { flexDirection: "row", gap: 10 },
  flex: { flex: 1 }
});
