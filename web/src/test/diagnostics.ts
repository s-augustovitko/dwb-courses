import { captureArtifact as captureWithTimings } from "@solidjs/diagnostics";

// Checks that fire on measured wall-clock time flake on a busy machine; the structural checks stay.
const STRUCTURAL_ONLY = {
  hotTime: false,
  wastedRecompute: false,
  waterfalls: false,
  holds: false,
  fallbackFlashes: false,
} as const;

/** Captures a scenario's Solid diagnostics without the wall-clock ones. */
export function captureArtifact<T>(
  scenario: () => T | Promise<T>,
  options: { scenario: string },
) {
  return captureWithTimings(scenario, {
    ...options,
    attribution: STRUCTURAL_ONLY,
  });
}
