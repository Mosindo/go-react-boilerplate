import React, { useEffect, useState } from "react";
import { StyleSheet, View } from "react-native";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { NativeStackScreenProps } from "@react-navigation/native-stack";
import { profileApi } from "../../api/endpoints";
import type { MyProfile } from "../../api/types";
import { errorMessage } from "../../lib/errors";
import { queryKeys } from "../../lib/queryKeys";
import { firstNameError, parseBirthdate } from "../../lib/validation";
import type { RootStackParamList } from "../../navigation/types";
import { Button, ErrorState, Header, Loading, Screen, useFeedback } from "../../ui";
import { draftFromProfile, draftToInput, type ProfileDraft } from "./draft";
import { PhotoGrid } from "./PhotoGrid";
import { AboutFields, BasicsFields, InterestsPicker, Section } from "./ProfileFields";
import { useMyProfile } from "./useMyProfile";

export function EditProfileScreen({ navigation }: NativeStackScreenProps<RootStackParamList, "EditProfile">) {
  const profile = useMyProfile();
  const client = useQueryClient();
  const { toast } = useFeedback();
  const [draft, setDraft] = useState<ProfileDraft | null>(null);
  const [errors, setErrors] = useState<Partial<Record<"firstName" | "birthdate" | "gender", string | null>>>({});

  useEffect(() => {
    if (profile.data && !draft) setDraft(draftFromProfile(profile.data));
  }, [profile.data, draft]);

  const save = useMutation({
    mutationFn: (input: Parameters<typeof profileApi.save>[0]) => profileApi.save(input),
    onSuccess: (p) => {
      client.setQueryData<MyProfile>(queryKeys.profile, p);
      void client.invalidateQueries({ queryKey: queryKeys.me });
      toast("Profil enregistré", "success");
      navigation.goBack();
    },
    onError: (err) => toast(errorMessage(err), "danger")
  });

  if (profile.isPending || (!draft && !profile.isError)) return <Loading />;
  if (profile.isError || !draft) {
    return (
      <Screen>
        <ErrorState message={errorMessage(profile.error)} onRetry={() => profile.refetch()} />
      </Screen>
    );
  }

  const update = (patch: Partial<ProfileDraft>) => setDraft((d) => (d ? { ...d, ...patch } : d));

  const submit = () => {
    const birth = parseBirthdate(draft.day, draft.month, draft.year);
    const nextErrors = { firstName: firstNameError(draft.firstName), birthdate: birth.error ?? null };
    setErrors(nextErrors);
    if (nextErrors.firstName || !birth.value) return;
    save.mutate(draftToInput(draft, birth.value));
  };

  return (
    <Screen keyboard scroll testID="edit-profile-screen">
      <Header back title="Modifier mon profil" />
      <View style={styles.sections}>
        <Section subtitle="Touchez une photo pour la remplacer, la supprimer ou en faire votre photo principale." title="Photos">
          <PhotoGrid photos={profile.data.photos} />
        </Section>
        <Section title="L'essentiel">
          <BasicsFields draft={draft} errors={errors} update={update} />
        </Section>
        <Section title="À propos">
          <AboutFields draft={draft} update={update} />
        </Section>
        <Section title="Centres d'intérêt">
          <InterestsPicker draft={draft} update={update} />
        </Section>
        <Button label="Enregistrer" loading={save.isPending} onPress={submit} testID="edit-save" />
      </View>
    </Screen>
  );
}

const styles = StyleSheet.create({
  sections: {
    gap: 32,
    paddingTop: 8
  }
});
