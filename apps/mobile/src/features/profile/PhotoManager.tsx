import React, { useState } from "react";
import { ActivityIndicator, Pressable, StyleSheet, View } from "react-native";
import { Ionicons } from "@expo/vector-icons";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { errorMessage } from "../../api/client";
import { deletePhoto, reorderPhotos, replacePhoto, uploadPhoto } from "../../api/profile";
import { queryKeys } from "../../api/queryKeys";
import type { MyProfile, Photo as PhotoT } from "../../api/types";
import { useStyles, useTheme } from "../../theme/ThemeProvider";
import type { Theme } from "../../theme/theme";
import { Button, Dialog, Photo, Text, showToast } from "../../ui";
import { pickCompressedPhoto } from "./media";

const SLOTS = 6;

type Props = {
  photos: PhotoT[];
  testID?: string;
};

export function PhotoManager({ photos, testID }: Props) {
  const theme = useTheme();
  const styles = useStyles(makeStyles);
  const queryClient = useQueryClient();
  const [selected, setSelected] = useState<PhotoT | null>(null);

  const applyPhotos = (next: PhotoT[]) => {
    queryClient.setQueryData<MyProfile>(queryKeys.myProfile, (data) =>
      data && data.profile ? { ...data, complete: next.length > 0, profile: { ...data.profile, photos: next } } : data
    );
    void queryClient.invalidateQueries({ queryKey: queryKeys.myProfile });
  };

  const mutation = useMutation({
    mutationFn: async (
      action:
        | { kind: "add" }
        | { kind: "replace"; id: string }
        | { kind: "delete"; id: string }
        | { kind: "main"; id: string }
    ) => {
      switch (action.kind) {
        case "add": {
          const uri = await pickCompressedPhoto();
          return uri ? uploadPhoto(uri) : null;
        }
        case "replace": {
          const uri = await pickCompressedPhoto();
          return uri ? replacePhoto(action.id, uri) : null;
        }
        case "delete":
          return deletePhoto(action.id);
        case "main": {
          const ids = [action.id, ...photos.map((p) => p.id).filter((id) => id !== action.id)];
          return reorderPhotos(ids);
        }
      }
    },
    onSuccess: (next) => {
      if (next) {
        applyPhotos(next);
      }
    },
    onError: (err) => showToast(errorMessage(err), "error")
  });

  const run = (action: Parameters<typeof mutation.mutate>[0]) => {
    setSelected(null);
    mutation.mutate(action);
  };

  return (
    <View style={styles.grid} testID={testID}>
      {Array.from({ length: SLOTS }).map((_, index) => {
        const photo = photos[index];
        if (photo) {
          return (
            <Pressable
              accessibilityLabel={index === 0 ? "Photo principale, options" : `Photo ${index + 1}, options`}
              accessibilityRole="button"
              key={photo.id}
              onPress={() => setSelected(photo)}
              style={styles.slot}
              testID={`photo-slot-${index}`}
            >
              <Photo style={styles.image} url={photo.url} />
              {index === 0 ? (
                <View style={styles.mainBadge}>
                  <Text style={{ color: theme.colors.onPrimary }} variant="caption">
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
            accessibilityLabel="Ajouter une photo"
            accessibilityRole="button"
            disabled={!isNext || mutation.isPending}
            key={`empty-${index}`}
            onPress={() => run({ kind: "add" })}
            style={[styles.slot, styles.empty, !isNext ? styles.dim : null]}
            testID={isNext ? "photo-add" : undefined}
          >
            {mutation.isPending && isNext ? (
              <ActivityIndicator color={theme.colors.primary} />
            ) : (
              <Ionicons color={isNext ? theme.colors.primary : theme.colors.textSubtle} name="add" size={28} />
            )}
          </Pressable>
        );
      })}

      <Dialog
        cancelLabel="Fermer"
        confirmLabel="Remplacer"
        onCancel={() => setSelected(null)}
        onConfirm={() => {
          if (selected) run({ kind: "replace", id: selected.id });
        }}
        title="Cette photo"
        visible={selected !== null}
      >
        <View style={styles.dialogActions}>
          {selected && photos[0]?.id !== selected.id ? (
            <Button
              icon="star-outline"
              label="Définir comme principale"
              onPress={() => run({ kind: "main", id: selected.id })}
              variant="secondary"
            />
          ) : null}
          {photos.length > 1 ? (
            <Button
              icon="trash-outline"
              label="Supprimer"
              onPress={() => {
                if (selected) run({ kind: "delete", id: selected.id });
              }}
              variant="danger"
            />
          ) : (
            <Text color="textMuted" variant="caption">
              Gardez au moins une photo : vous pouvez la remplacer.
            </Text>
          )}
        </View>
      </Dialog>
    </View>
  );
}

const makeStyles = (t: Theme) =>
  StyleSheet.create({
    grid: { flexDirection: "row", flexWrap: "wrap", gap: t.spacing.xs },
    slot: {
      width: "31.5%",
      aspectRatio: 3 / 4,
      borderRadius: t.radius.md,
      overflow: "hidden",
      backgroundColor: t.colors.surfaceAlt
    },
    image: { width: "100%", height: "100%" },
    empty: {
      alignItems: "center",
      justifyContent: "center",
      borderWidth: 1.5,
      borderStyle: "dashed",
      borderColor: t.colors.border
    },
    dim: { opacity: 0.5 },
    mainBadge: {
      position: "absolute",
      left: 6,
      bottom: 6,
      backgroundColor: t.colors.primary,
      borderRadius: t.radius.pill,
      paddingHorizontal: 8,
      paddingVertical: 2
    },
    dialogActions: { gap: t.spacing.xs }
  });
