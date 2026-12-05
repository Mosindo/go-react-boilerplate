import React, { createContext, useContext, useEffect, useState } from "react";

type Gate = { inProgress: boolean; finish: () => void };
const OnboardingContext = createContext<Gate>({ inProgress: false, finish: () => undefined });

/**
 * Keeps the onboarding flow on screen until the member taps "finish", even
 * though the profile technically becomes complete with the first photo.
 */
export function OnboardingGateProvider({
  complete,
  children
}: {
  complete: boolean | undefined;
  children: React.ReactNode;
}) {
  const [inProgress, setInProgress] = useState(false);
  useEffect(() => {
    if (complete === false) {
      setInProgress(true);
    }
  }, [complete]);
  return (
    <OnboardingContext.Provider value={{ inProgress, finish: () => setInProgress(false) }}>
      {children}
    </OnboardingContext.Provider>
  );
}

export function useOnboardingGate() {
  return useContext(OnboardingContext);
}
