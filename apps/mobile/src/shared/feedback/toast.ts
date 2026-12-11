import { useSyncExternalStore } from "react";

export type Toast = { id: number; title: string; body?: string; tone?: "default" | "danger" | "success" };

let current: Toast | null = null;
let nextId = 1;
let timer: ReturnType<typeof setTimeout> | null = null;
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((listener) => listener());
}

export function showToast(toast: Omit<Toast, "id">, durationMs = 3500) {
  current = { ...toast, id: nextId++ };
  if (timer) {
    clearTimeout(timer);
  }
  timer = setTimeout(dismissToast, durationMs);
  emit();
}

export function dismissToast() {
  current = null;
  if (timer) {
    clearTimeout(timer);
    timer = null;
  }
  emit();
}

export function useToast(): Toast | null {
  return useSyncExternalStore(
    (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    () => current,
    () => current
  );
}
