import { createContext, useContext } from "react";

/** Lets the onboarding flow tell the navigator it is finished. */
export const OnboardingDoneContext = createContext<() => void>(() => undefined);

export function useOnboardingDone(): () => void {
  return useContext(OnboardingDoneContext);
}
