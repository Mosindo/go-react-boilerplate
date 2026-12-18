import React, { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { savePreferences } from "../../api/profile";
import type { Gender, MyProfile } from "../../api/types";
import { GenderMultiSelect } from "../../components/GenderPicker";
import { useMyProfile } from "../../hooks/queries";
import { queryClient, queryKeys } from "../../hooks/queryClient";
import type { AppScreenProps } from "../../navigation/types";
import { showToast } from "../../shared/feedback";
import { Button, Card, LoadingState, Notice, Screen, Stepper, Text } from "../../shared/ui";
import { interestedInLabels } from "../../utils/format";
import { resetDeck } from "../discover/deckStore";

function Form({ profile, onSaved }: { profile: MyProfile; onSaved: () => void }) {
  const p = profile.preferences;
  const [interestedIn, setInterestedIn] = useState<Gender[]>(p.interestedIn);
  const [minAge, setMinAge] = useState(p.minAge);
  const [maxAge, setMaxAge] = useState(p.maxAge);
  const [distance, setDistance] = useState(p.maxDistanceKm);

  const mutation = useMutation({
    mutationFn: savePreferences,
    onSuccess: (saved) => {
      queryClient.setQueryData(queryKeys.myProfile, saved);
      resetDeck();
      showToast("Préférences enregistrées.", "success");
      onSaved();
    },
    onError: (err: Error) => showToast(err.message, "danger")
  });

  return (
    <Screen
      edges={["left", "right"]}
      footer={
        <Button
          label="Enregistrer"
          loading={mutation.isPending}
          onPress={() => mutation.mutate({ interestedIn, minAge, maxAge, maxDistanceKm: distance })}
          style={{ width: "100%", maxWidth: 560 }}
          testID="preferences-save"
        />
      }
      scroll
      testID="preferences-screen"
    >
      <GenderMultiSelect
        label="Je souhaite rencontrer"
        labels={interestedInLabels}
        onChange={setInterestedIn}
        testIDPrefix="pref-interested"
        value={interestedIn}
      />
      <Card>
        <Text variant="heading">Âge</Text>
        <Stepper label="Minimum" max={maxAge} min={18} onChange={setMinAge} value={minAge} format={(v) => `${v} ans`} />
        <Stepper label="Maximum" max={99} min={minAge} onChange={setMaxAge} value={maxAge} format={(v) => `${v} ans`} />
      </Card>
      <Card>
        <Text variant="heading">Distance</Text>
        <Stepper
          label="Jusqu'à"
          max={500}
          min={5}
          onChange={setDistance}
          step={5}
          value={distance}
          format={(v) => `${v} km`}
          testID="pref-distance"
        />
        {!profile.hasLocation ? (
          <Notice message="Activez la localisation dans Confidentialité pour filtrer par distance." />
        ) : null}
      </Card>
      <Text tone="subtle" variant="caption">
        Les critères sont réciproques : vous voyez les personnes qui correspondent à vos préférences et dont vous correspondez aux
        leurs.
      </Text>
    </Screen>
  );
}

export default function PreferencesScreen({ navigation }: AppScreenProps<"Preferences">) {
  const { data } = useMyProfile();
  if (!data) return <LoadingState />;
  return <Form onSaved={() => navigation.goBack()} profile={data} />;
}
