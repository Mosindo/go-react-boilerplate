import React, { useState } from "react";
import { ActivityIndicator, Modal, Pressable, StyleSheet, View } from "react-native";
import { Image } from "expo-image";
import { Ionicons } from "@expo/vector-icons";
import { useQueryClient } from "@tanstack/react-query";
import { profileApi } from "../api/profile";
import type { OwnProfile, Photo } from "../api/types";
import { errorMessage } from "../api/errors";
import { absoluteUrl } from "../config";
import { keys } from "../hooks/queries";
import { pickProfilePhoto } from "../lib/photos";
import { MAX_PHOTOS } from "../lib/validation";
import { radii, spacing, useTheme } from "../theme";
import { Button, Text, confirm, showToast } from "../ui";

/** Six-slot photo manager: add, replace, set as main, reorder, delete. */
export function PhotoGrid({ photos }: { photos: Photo[] }) {
  const { colors } = useTheme();
  const client = useQueryClient();
  const [busySlot, setBusySlot] = useState<number | null>(null);
  const [menuFor, setMenuFor] = useState<Photo | null>(null);

  const applyPhotos = (next: Photo[]) => {
    client.setQueryData<OwnProfile>(keys.profile, (p) => (p ? { ...p, photos: next } : p));
    void client.invalidateQueries({ queryKey: keys.profile });
  };

  const run = async (slot: number, task: () => Promise<Photo[]>, success?: string) => {
    setBusySlot(slot);
    try {
      applyPhotos(await task());
      if (success) showToast(success, "success");
    } catch (error) {
      showToast(errorMessage(error), "error");
    } finally {
      setBusySlot(null);
    }
  };

  const add = async (slot: number) => {
    const picked = await pickProfilePhoto();
    if ("error" in picked) return showToast(picked.error, "error");
    if ("cancelled" in picked) return;
    await run(slot, () => profileApi.uploadPhoto(picked.image), "Photo ajoutée");
  };

  const replace = async (photo: Photo) => {
    setMenuFor(null);
    const picked = await pickProfilePhoto();
    if ("error" in picked) return showToast(picked.error, "error");
    if ("cancelled" in picked) return;
    await run(photo.position, () => profileApi.replacePhoto(photo.id, picked.image), "Photo remplacée");
  };

  const move = async (photo: Photo, to: number) => {
    setMenuFor(null);
    const ids = photos.map((p) => p.id).filter((id) => id !== photo.id);
    ids.splice(to, 0, photo.id);
    await run(photo.position, () => profileApi.reorderPhotos(ids));
  };

  const remove = async (photo: Photo) => {
    setMenuFor(null);
    const ok = await confirm({ title: "Supprimer cette photo ?", confirmLabel: "Supprimer", destructive: true });
    if (ok) await run(photo.position, () => profileApi.deletePhoto(photo.id), "Photo supprimée");
  };

  return (
    <View style={styles.grid}>
      {Array.from({ length: MAX_PHOTOS }).map((_, slot) => {
        const photo = photos[slot];
        const busy = busySlot === slot;
        return (
          <Pressable
            key={photo?.id ?? `empty-${slot}`}
            accessibilityRole="button"
            accessibilityLabel={photo ? `Gérer la photo ${slot + 1}` : "Ajouter une photo"}
            testID={photo ? `photo-slot-${slot}` : `photo-add-${slot}`}
            disabled={busySlot !== null || (!photo && slot !== photos.length)}
            onPress={() => (photo ? setMenuFor(photo) : add(slot))}
            style={[
              styles.slot,
              { backgroundColor: colors.surfaceMuted, borderColor: photo ? "transparent" : colors.border },
              !photo && slot !== photos.length ? { opacity: 0.5 } : null
            ]}
          >
            {photo ? (
              <Image
                source={{ uri: absoluteUrl(photo.url), cacheKey: photo.id }}
                style={StyleSheet.absoluteFill}
                contentFit="cover"
              />
            ) : (
              <Ionicons name="add" size={30} color={colors.primary} />
            )}
            {slot === 0 && photo ? (
              <View style={[styles.mainBadge, { backgroundColor: colors.primary }]}>
                <Text variant="caption" style={{ color: colors.onPrimary, fontWeight: "700" }}>
                  Principale
                </Text>
              </View>
            ) : null}
            {busy ? (
              <View style={[StyleSheet.absoluteFill, styles.busy, { backgroundColor: colors.overlay }]}>
                <ActivityIndicator color="#FFFFFF" />
              </View>
            ) : null}
          </Pressable>
        );
      })}

      <Modal transparent visible={!!menuFor} animationType="fade" onRequestClose={() => setMenuFor(null)}>
        <Pressable style={[styles.backdrop, { backgroundColor: colors.overlay }]} onPress={() => setMenuFor(null)}>
          <View style={[styles.sheet, { backgroundColor: colors.surfaceRaised }]}>
            <Text variant="heading">Photo {menuFor ? menuFor.position + 1 : ""}</Text>
            {menuFor && menuFor.position > 0 ? (
              <Button
                label="Définir comme principale"
                variant="secondary"
                icon="star-outline"
                onPress={() => move(menuFor, 0)}
              />
            ) : null}
            {menuFor && menuFor.position > 0 ? (
              <Button
                label="Avancer"
                variant="outline"
                icon="arrow-back"
                onPress={() => move(menuFor, menuFor.position - 1)}
              />
            ) : null}
            {menuFor && menuFor.position < photos.length - 1 ? (
              <Button
                label="Reculer"
                variant="outline"
                icon="arrow-forward"
                onPress={() => move(menuFor, menuFor.position + 1)}
              />
            ) : null}
            <Button
              label="Remplacer"
              variant="outline"
              icon="swap-horizontal"
              onPress={() => menuFor && replace(menuFor)}
            />
            {photos.length > 1 ? (
              <Button
                label="Supprimer"
                variant="ghost"
                icon="trash-outline"
                onPress={() => menuFor && remove(menuFor)}
              />
            ) : null}
          </View>
        </Pressable>
      </Modal>
    </View>
  );
}

const styles = StyleSheet.create({
  grid: { flexDirection: "row", flexWrap: "wrap", gap: spacing.sm },
  slot: {
    width: "31%",
    flexGrow: 1,
    aspectRatio: 4 / 5,
    borderRadius: radii.md,
    borderWidth: 1.5,
    borderStyle: "dashed",
    overflow: "hidden",
    alignItems: "center",
    justifyContent: "center"
  },
  mainBadge: {
    position: "absolute",
    left: 6,
    bottom: 6,
    borderRadius: radii.pill,
    paddingHorizontal: 8,
    paddingVertical: 2
  },
  busy: { alignItems: "center", justifyContent: "center" },
  backdrop: { flex: 1, justifyContent: "flex-end" },
  sheet: {
    borderTopLeftRadius: radii.xl,
    borderTopRightRadius: radii.xl,
    padding: spacing.xl,
    gap: spacing.sm,
    width: "100%",
    maxWidth: 640,
    alignSelf: "center"
  }
});
