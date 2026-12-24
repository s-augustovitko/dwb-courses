import "@testing-library/jest-dom/vitest";
import "@solidjs/diagnostics/vitest";
import { cleanup } from "@solidjs/testing-library";
import * as v from "valibot";
import { afterEach, vi } from "vitest";

// Testing Library only auto-cleans when Vitest globals are on; they stay off.
afterEach(cleanup);
// Restore real timers for tests that switch to fake ones (restoreMocks doesn't).
afterEach(() => {
  vi.useRealTimers();
});

// jsdom lacks the observers and Web Animations @dnd-kit/dom uses; tests never lay out or animate.
class NoopObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
  takeRecords() {
    return [];
  }
}
globalThis.ResizeObserver ??= NoopObserver;
globalThis.IntersectionObserver ??=
  NoopObserver as unknown as typeof IntersectionObserver;
Document.prototype.getAnimations ??= () => [];
Element.prototype.getAnimations ??= () => [];
// jsdom has no layout, so it lacks scrollIntoView.
Element.prototype.scrollIntoView ??= () => {};
window.matchMedia ??= (query) => ({
  matches: false,
  media: query,
  onchange: null,
  addListener() {},
  removeListener() {},
  addEventListener() {},
  removeEventListener() {},
  dispatchEvent: () => false,
});
Element.prototype.animate ??= () =>
  ({ finished: Promise.resolve(), cancel() {} }) as unknown as Animation;

// jsdom implements neither and logs "Not implemented" for each call. Tests never scroll; the
// 2D context draws nothing, with just what the QR code drawing calls.
window.scrollTo = () => {};
HTMLCanvasElement.prototype.getContext = (() => ({
  createImageData: (width: number, height: number) => ({
    data: new Uint8ClampedArray(width * height * 4),
  }),
  putImageData() {},
  clearRect() {},
  beginPath() {},
  arc() {},
  fill() {},
  drawImage() {},
})) as unknown as HTMLCanvasElement["getContext"];

// Same parse config as src/index.tsx.
v.setGlobalConfig({ abortPipeEarly: true });
