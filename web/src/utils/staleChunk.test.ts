import { afterEach, describe, expect, it, vi } from "vitest";
import { reloadOnStaleChunk } from "./staleChunk";

const NOW = new Date("2026-06-01T12:00:00Z").getTime();

describe("reloadOnStaleChunk", () => {
  afterEach(() => {
    sessionStorage.clear();
    vi.useRealTimers();
  });

  it.each([
    { name: "first failure", lastReloadAt: null, wantReload: true },
    { name: "reloaded long ago", lastReloadAt: NOW - 10_000, wantReload: true },
    {
      name: "reloaded just before",
      lastReloadAt: NOW - 9_999,
      wantReload: false,
    },
    { name: "reloaded right now", lastReloadAt: NOW, wantReload: false },
  ])("$name", ({ lastReloadAt, wantReload }) => {
    vi.useFakeTimers({ now: NOW });
    if (lastReloadAt !== null) {
      sessionStorage.setItem("staleChunkReloadAt", String(lastReloadAt));
    }
    // jsdom does not implement navigation, so reload is observed instead of run.
    const reload = vi.fn();
    vi.stubGlobal("location", { reload });
    const event = new Event("vite:preloadError", { cancelable: true });

    reloadOnStaleChunk(event);

    expect(reload).toHaveBeenCalledTimes(wantReload ? 1 : 0);
    // A cancelled event stops Vite from throwing; otherwise the error page shows.
    expect(event.defaultPrevented).toBe(wantReload);
    expect(sessionStorage.getItem("staleChunkReloadAt")).toBe(
      String(wantReload ? NOW : lastReloadAt),
    );
  });
});
