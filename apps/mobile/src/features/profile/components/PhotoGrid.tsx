import { Ionicons } from "@expo/vector-icons";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Image } from "expo-image";
import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";
import { errorMessage, mediaUrl } from "../../../api/client";
import { photosApi } from "../../../api/lueur";
import type { MyProfile, Photo } from "../../../api/types";
import { keys } from "../../../state/queryClient";
import { radii, spacing, useTheme } from "../../../theme";
import { Button, Text, showToast } from "../../../ui";
import { pickPhoto } from "../photoPicker";

const SLOTS = 6;

/** Manages up to six photos: add, replace, set as main (reorder) and delete. */
export function PhotoGrid({ photos }: { photos: Photo[] }) {
  const { colors } = useTheme();
  const qc = useQueryClient();
  const [selected, setSelected] = useState<string | null>(null);

  const setPhotos = (next: Photo[]) => qc.setQueryData<MyProfile>(keys.profile, (p) => (p ? { ...p, photos: next } : p));

  const run = useMutation({
    mutationFn: async (action: { kind: "add" } | { kind: "replace"; id: string } | { kind: "main"; id: string } | { kind: "delete"; id: string }) => {
      if (action.kind === "add" || action.kind === "replace") {
        const uri = await pickPhoto();
        if (!uri) return null;
        if (action.kind === "add") {
          const photo = await photosApi.upload(uri);
          return [...photos, photo];
        }
        const photo = await photosApi.replace(action.id, uri);
        // The server assigns a new id on replacement (old signed URLs stop working).
        return photos.map((p) => (p.id === action.id ? photo : p));
      }
      if (action.kind === "main") {
        return photosApi.reorder([action.id, ...photos.filter((p) => p.id !== action.id).map((p) => p.id)]);
      }
      await photosApi.remove(action.id);
      return photos.filter((p) => p.id !== action.id).map((p, i) => ({ ...p, position: i }));
    },
    onSuccess: (next) => {
      if (!next) return;
      setPhotos(next);
      setSelected(null);
      void qc.invalidateQueries({ queryKey: keys.profile });
    },
    onError: (error) => showToast(errorMessage(error), "error")
  });

  const selectedPhoto = photos.find((p) => p.id === selected) ?? null;

  return (
    <View style={styles.wrap}>
      <View style={styles.grid}>
        {Array.from({ length: SLOTS }).map((_, index) => {
          const photo = photos[index];
          if (photo) {
            const isSelected = photo.id === selected;
            return (
              <Pressable
                key={photo.id}
                accessibilityRole="button"
                accessibilityLabel={index === 0 ? "Photo principale, options" : `Photo ${index + 1}, options`}
                onPress={() => setSelected(isSelected ? null : photo.id)}
                style={[styles.slot, { borderColor: isSelected ? colors.primary : "transparent" }]}
                testID={`photo-slot-${index}`}
              >
                <Image source={{ uri: mediaUrl(photo.url) ?? undefined }} style={styles.image} contentFit="cover" transition={150} />
                {index === 0 ? (
                  <View style={[styles.mainBadge, { backgroundColor: colors.primary }]}>
                    <Text variant="caption" weight="700" tone="onPrimary">
                      Principale
                    </Text>
                  </View>
                ) : null}
              </Pressable>
            );
          }
          const isNext = index === photos.length;
          return (
            <Pressable
              key={`empty-${index}`}
              accessibilityRole="button"
              accessibilityLabel="Ajouter une photo"
              disabled={!isNext || run.isPending}
              onPress={() => run.mutate({ kind: "add" })}
              style={[styles.slot, styles.empty, { borderColor: colors.borderStrong, backgroundColor: colors.surfaceAlt }]}
              testID={isNext ? "photo-add" : undefined}
            >
              {isNext && run.isPending ? (
                <ActivityIndicator color={colors.primary} />
              ) : (
                <Ionicons name="add" size={28} color={isNext ? colors.primary : colors.textSubtle} />
              )}
            </Pressable>
          );
        })}
      </View>
      {selectedPhoto ? (
        <View style={styles.actions}>
          {photos[0]?.id !== selectedPhoto.id ? (
            <Button label="Principale" size="md" variant="secondary" fullWidth={false} onPress={() => run.mutate({ kind: "main", id: selectedPhoto.id })} />
          ) : null}
          <Button label="Remplacer" size="md" variant="secondary" fullWidth={false} onPress={() => run.mutate({ kind: "replace", id: selectedPhoto.id })} />
          <Button
            label="Supprimer"
            size="md"
            variant="danger"
            fullWidth={false}
            disabled={photos.length <= 1}
            onPress={() => run.mutate({ kind: "delete", id: selectedPhoto.id })}
          />
        </View>
      ) : (
        <Text variant="caption" tone="subtle">
          {photos.length === 0
            ? "Ajoutez au moins une photo où l'on voit bien votre visage."
            : "Touchez une photo pour la définir comme principale, la remplacer ou la supprimer."}
        </Text>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  wrap: { gap: spacing.sm },
  grid: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
  slot: { width: "31.8%", aspectRatio: 4 / 5, borderRadius: radii.md, overflow: "hidden", borderWidth: 2 },
  empty: { borderStyle: "dashed", alignItems: "center", justifyContent: "center" },
  image: { width: "100%", height: "100%" },
  mainBadge: { position: "absolute", left: 6, bottom: 6, paddingHorizontal: 6, paddingVertical: 2, borderRadius: radii.pill },
  actions: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }
});
