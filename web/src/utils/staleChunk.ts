const RELOADED_AT_KEY = "staleChunkReloadAt";
const RELOAD_WINDOW_MS = 10_000;

/**
 * Handles `vite:preloadError`: a deploy removed the lazy chunks an open tab still points to, so
 * reload to get the new ones. A failure again right after reloading shows the error instead.
 */
export function reloadOnStaleChunk(event: Event) {
  const reloadedAt = Number(sessionStorage.getItem(RELOADED_AT_KEY));
  if (Date.now() - reloadedAt < RELOAD_WINDOW_MS) {
    return;
  }

  sessionStorage.setItem(RELOADED_AT_KEY, String(Date.now()));
  event.preventDefault();
  location.reload();
}
