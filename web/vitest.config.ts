import { defineConfig, mergeConfig } from "vitest/config";
import viteConfig from "./vite.config";

export default mergeConfig(
  viteConfig,
  defineConfig({
    test: {
      environment: "jsdom",
      include: ["src/**/*.test.{ts,tsx}"],
      setupFiles: ["src/test/setup.ts"],
      // Every test starts clean and must pass in any order.
      restoreMocks: true,
      unstubGlobals: true,
      unstubEnvs: true,
      sequence: { shuffle: true },
      allowOnly: false,
    },
  }),
);
