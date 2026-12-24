import { createSignal, onSettled } from "solid-js";

const SCREEN_MARGIN_PX = 8;

type Anchor = Pick<DOMRect, "top" | "bottom">;

/** The fixed menu's top: below the input, else above it, never over it. When it fits on neither
 * side it takes the side with more room (below on a tie) and scrolls within `maxHeight`. */
export function menuTop(input: Anchor, height: number, viewportHeight: number) {
  const roomBelow = viewportHeight - SCREEN_MARGIN_PX - input.bottom;
  const roomAbove = input.top - SCREEN_MARGIN_PX;
  if (height <= roomBelow) return { top: input.bottom, maxHeight: undefined };
  if (height <= roomAbove) {
    return { top: input.top - height, maxHeight: undefined };
  }
  if (roomBelow >= roomAbove)
    return { top: input.bottom, maxHeight: roomBelow };
  return { top: SCREEN_MARGIN_PX, maxHeight: roomAbove };
}

/** The fixed menu's left: aligned with the input, moved left as far as needed to stay on screen. */
export function menuLeft(
  inputLeft: number,
  width: number,
  viewportWidth: number,
) {
  const rightmost = viewportWidth - SCREEN_MARGIN_PX - width;
  return Math.max(SCREEN_MARGIN_PX, Math.min(inputLeft, rightmost));
}

type MenuElements = {
  container?: HTMLElement;
  input?: HTMLElement;
  menu?: HTMLElement;
};

type MenuHandlers = {
  isOpen: () => boolean;
  onOutsideClick: () => void;
  onEscape: () => void;
};

/**
 * Keeps a menu fixed to the screen under its input, so a modal's scrolling body cannot clip it,
 * and reports clicks outside it and Escape while it is open.
 */
export function createMenuPlacement(
  elements: () => MenuElements,
  handlers: MenuHandlers,
) {
  const [place, setPlace] = createSignal<{
    top: number;
    left: number;
    maxHeight: number | undefined;
  }>({ top: 0, left: 0, maxHeight: undefined });

  // The viewport without its scrollbars; scrollHeight is the menu's height before maxHeight.
  const update = () => {
    const { input, menu } = elements();
    if (!input || !menu) return;
    const box = input.getBoundingClientRect();
    const viewport = document.documentElement;
    setPlace({
      ...menuTop(box, menu.scrollHeight, viewport.clientHeight),
      left: menuLeft(box.left, menu.offsetWidth, viewport.clientWidth),
    });
  };

  onSettled(() => {
    const handleDocumentClick = (e: MouseEvent) => {
      const { container } = elements();
      if (container && !e.composedPath().includes(container)) {
        handlers.onOutsideClick();
      }
    };
    // Capture phase, so an enclosing Modal sees the Escape as handled.
    const handleKeydown = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || !handlers.isOpen()) return;
      e.preventDefault();
      handlers.onEscape();
    };
    // Capture phase, to follow the input when any container scrolls.
    const handleMove = () => {
      if (handlers.isOpen()) update();
    };

    document.addEventListener("click", handleDocumentClick);
    document.addEventListener("keydown", handleKeydown, true);
    document.addEventListener("scroll", handleMove, true);
    window.addEventListener("resize", handleMove);

    return () => {
      document.removeEventListener("click", handleDocumentClick);
      document.removeEventListener("keydown", handleKeydown, true);
      document.removeEventListener("scroll", handleMove, true);
      window.removeEventListener("resize", handleMove);
    };
  });

  return { place, update };
}
