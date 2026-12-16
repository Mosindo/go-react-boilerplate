import React, { useState } from "react";
import { ActivityIndicator, Pressable, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { errorMessage } from "../../api/client";
import type { Photo } from "../../api/types";
import { useTheme } from "../../theme";
import { Dialog, ProfilePhoto, Text, showToast } from "../../ui";
import { usePhotoMutation } from "./hooks";
import { pickPhotoForUpload } from "./photoPicker";

const SLOTS = 6;

/**
 * Six-slot photo editor: add, replace, delete, and "set as main" (reorder).
 * The first photo is the main one shown in discovery.
 */
export function PhotoGrid({ photos }: { photos: Photo[] }) {
  const { colors, radii, spacing } = useTheme();
  const mutation = usePhotoMutation();
  const [selected, setSelected] = useState<Photo | null>(null);
  const [busySlot, setBusySlot] = useState<number | null>(null);

  const run = async (slot: number, action: () => Promise<unknown>, success?: string) => {
    setBusySlot(slot);
    try {
      await action();
      if (success) {
        showToast(success, "success");
      }
    } catch (e) {
      showToast(errorMessage(e), "error");
    } finally {
      setBusySlot(null);
    }
  };

  const add = (slot: number) =>
    run(slot, async () => {
      const form = await pickPhotoForUpload();
      if (form) {
        await mutation.mutateAsync({ kind: "upload", form });
      }
    });

  const closeAnd = (fn: () => void) => {
    setSelected(null);
    fn();
  };

  return (
    <View style={{ flexDirection: "row", flexWrap: "wrap", gap: spacing.xs }}>
      {Array.from({ length: SLOTS }).map((_, slot) => {
        const photo = photos[slot];
        const busy = busySlot === slot;
        return (
          <Pressable
            accessibilityLabel={photo ? `Photo ${slot + 1}${slot === 0 ? ", photo principale" : ""}` : "Ajouter une photo"}
            accessibilityRole="button"
            disabled={busySlot !== null || (!photo && slot !== photos.length)}
            key={photo?.id ?? `empty-${slot}`}
            onPress={() => (photo ? setSelected(photo) : add(slot))}
            style={{ width: "31.5%", aspectRatio: 4 / 5, borderRadius: radii.md, overflow: "hidden" }}
            testID={photo ? `photo-slot-${slot}` : `photo-add-${slot}`}
          >
            {photo ? (
              <ProfilePhoto photo={photo} style={{ width: "100%", height: "100%" }} />
            ) : (
              <View
                style={{
                  flex: 1,
                  borderWidth: 1.5,
                  borderStyle: "dashed",
                  borderColor: slot === photos.length ? colors.primary : colors.border,
                  borderRadius: radii.md,
                  alignItems: "center",
                  justifyContent: "center",
                  backgroundColor: colors.surfaceMuted
                }}
              >
                <Ionicons color={slot === photos.length ? colors.primary : colors.textSubtle} name="add" size={28} />
              </View>
            )}
            {slot === 0 && photo ? (
              <View style={{ position: "absolute", left: 6, bottom: 6, backgroundColor: colors.primary, borderRadius: radii.pill, paddingHorizontal: 8, paddingVertical: 2 }}>
                <Text tone="onPrimary" variant="overline">
                  Principale
                </Text>
              </View>
            ) : null}
            {busy ? (
              <View style={{ position: "absolute", top: 0, left: 0, right: 0, bottom: 0, backgroundColor: colors.overlay, alignItems: "center", justifyContent: "center" }}>
                <ActivityIndicator color="#fff" />
              </View>
            ) : null}
          </Pressable>
        );
      })}

      <Dialog
        cancelLabel="Fermer"
        confirmLabel="Remplacer la photo"
        onCancel={() => setSelected(null)}
        onConfirm={() => {
          const photo = selected;
          if (!photo) {
            return;
          }
          closeAnd(() =>
            run(photo.position, async () => {
              const form = await pickPhotoForUpload();
              if (form) {
                await mutation.mutateAsync({ kind: "replace", photoId: photo.id, form });
              }
            })
          );
        }}
        title="Modifier la photo"
        visible={selected !== null}
      >
        <View style={{ gap: spacing.xs }}>
          {selected && selected.position > 0 ? (
            <Pressable
              accessibilityRole="button"
              onPress={() => {
                const photo = selected;
                closeAnd(() =>
                  run(photo.position, () => mutation.mutateAsync({ kind: "reorder", photoIds: [photo.id, ...photos.filter((p) => p.id !== photo.id).map((p) => p.id)] }), "Photo principale mise à jour")
                );
              }}
              style={{ flexDirection: "row", gap: spacing.xs, alignItems: "center", paddingVertical: spacing.xs }}
            >
              <Ionicons color={colors.primary} name="star-outline" size={20} />
              <Text tone="primary" variant="label">
                Définir comme photo principale
              </Text>
            </Pressable>
          ) : null}
          {photos.length > 1 ? (
            <Pressable
              accessibilityRole="button"
              onPress={() => {
                const photo = selected;
                if (photo) {
                  closeAnd(() => run(photo.position, () => mutation.mutateAsync({ kind: "remove", photoId: photo.id }), "Photo supprimée"));
                }
              }}
              style={{ flexDirection: "row", gap: spacing.xs, alignItems: "center", paddingVertical: spacing.xs }}
            >
              <Ionicons color={colors.danger} name="trash-outline" size={20} />
              <Text tone="danger" variant="label">
                Supprimer
              </Text>
            </Pressable>
          ) : (
            <Text tone="muted" variant="caption">
              Votre profil doit garder au moins une photo : vous pouvez la remplacer.
            </Text>
          )}
        </View>
      </Dialog>
    </View>
  );
}
