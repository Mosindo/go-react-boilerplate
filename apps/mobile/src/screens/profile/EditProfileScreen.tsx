import React, { useEffect, useRef, useState } from "react";
import { View } from "react-native";
import { errorMessage } from "../../api/client";
import { AboutFields, BasicsFields, type AboutValue, type BasicsErrors, type BasicsValue } from "../../features/profile/ProfileFields";
import { PhotoManager } from "../../features/profile/PhotoManager";
import { useInterests, useMyProfile, useSaveProfile } from "../../hooks/useProfile";
import type { AppScreenProps } from "../../navigation/types";
import { useTheme } from "../../theme";
import { Button, ErrorState, InlineError, Loading, Screen, SectionTitle, showToast } from "../../shared/ui";
import { validateBirthdate, validateFirstName } from "../../utils/validation";

export default function EditProfileScreen({ navigation }: AppScreenProps<"EditProfile">) {
  const { spacing } = useTheme();
  const profileQuery = useMyProfile();
  const interestsQuery = useInterests();
  const saveProfile = useSaveProfile();
  const [basics, setBasics] = useState<BasicsValue>({ firstName: "", birthdate: "", gender: null });
  const [about, setAbout] = useState<AboutValue>({ bio: "", city: "", interestIds: [] });
  const [errors, setErrors] = useState<BasicsErrors>({});
  const hydrated = useRef(false);

  useEffect(() => {
    const profile = profileQuery.data;
    if (!profile || hydrated.current) {
      return;
    }
    hydrated.current = true;
    setBasics({ firstName: profile.firstName, birthdate: profile.birthdate, gender: profile.gender });
    setAbout({ bio: profile.bio, city: profile.city, interestIds: profile.interests.map((interest) => interest.id) });
  }, [profileQuery.data]);

  if (profileQuery.isPending) {
    return <Loading />;
  }
  if (profileQuery.isError || !profileQuery.data) {
    return <ErrorState message={profileQuery.isError ? errorMessage(profileQuery.error) : "Profile unavailable."} onRetry={() => void profileQuery.refetch()} />;
  }

  function save() {
    const nextErrors: BasicsErrors = {
      firstName: validateFirstName(basics.firstName),
      birthdate: validateBirthdate(basics.birthdate),
      gender: basics.gender ? null : "Choose an option."
    };
    setErrors(nextErrors);
    if (nextErrors.firstName || nextErrors.birthdate || !basics.gender) {
      return;
    }
    saveProfile.mutate(
      {
        firstName: basics.firstName.trim(),
        birthdate: basics.birthdate.trim(),
        gender: basics.gender,
        bio: about.bio.trim(),
        city: about.city.trim(),
        interestIds: about.interestIds
      },
      {
        onSuccess: () => {
          showToast({ title: "Profile saved", tone: "success" });
          navigation.goBack();
        }
      }
    );
  }

  return (
    <Screen
      scroll
      edges={[]}
      footer={<Button label="Save changes" fullWidth loading={saveProfile.isPending} onPress={save} testID="edit-profile-save-button" />}
    >
      <SectionTitle>Photos</SectionTitle>
      <PhotoManager photos={profileQuery.data.photos} addButtonTestID="edit-profile-add-photo-button" />
      <SectionTitle>Basics</SectionTitle>
      <BasicsFields value={basics} errors={errors} onChange={setBasics} />
      <SectionTitle>About</SectionTitle>
      <AboutFields value={about} interests={interestsQuery.data} interestsLoading={interestsQuery.isPending} onChange={setAbout} />
      <View style={{ marginTop: spacing.md }}>
        <InlineError message={saveProfile.isError ? errorMessage(saveProfile.error) : null} />
      </View>
    </Screen>
  );
}
