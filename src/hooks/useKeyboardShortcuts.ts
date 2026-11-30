import { useEffect } from "react";

interface ShortcutHandlers {
  onGoLive: () => void;
  onNextSlide: () => void;
  onPrevSlide: () => void;
  onBlackScreen: () => void;
  onClearOutput: () => void;
  onNewSong: () => void;
  onSearch: () => void;
  onSaveService: () => void;
  onOpenService: () => void;
}

export function useKeyboardShortcuts(handlers: ShortcutHandlers) {
  useEffect(() => {
    function handleKeyDown(e: KeyboardEvent) {
      const target = e.target as HTMLElement;
      const isInput = target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.tagName === "SELECT";

      if (e.ctrlKey || e.metaKey) {
        switch (e.key.toLowerCase()) {
          case "n":
            e.preventDefault();
            handlers.onNewSong();
            return;
          case "f":
            e.preventDefault();
            handlers.onSearch();
            return;
          case "s":
            e.preventDefault();
            handlers.onSaveService();
            return;
          case "o":
            e.preventDefault();
            handlers.onOpenService();
            return;
        }
      }

      if (isInput) return;

      switch (e.key) {
        case " ":
        case "Enter":
          e.preventDefault();
          handlers.onGoLive();
          break;
        case "ArrowRight":
        case "PageDown":
          e.preventDefault();
          handlers.onNextSlide();
          break;
        case "ArrowLeft":
        case "PageUp":
          e.preventDefault();
          handlers.onPrevSlide();
          break;
        case "b":
        case "B":
          e.preventDefault();
          handlers.onBlackScreen();
          break;
        case "Escape":
          e.preventDefault();
          handlers.onClearOutput();
          break;
      }
    }

    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [handlers]);
}
