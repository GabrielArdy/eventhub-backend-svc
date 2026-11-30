import { useState, useEffect, useCallback, useMemo } from "react";
import { invoke } from "@tauri-apps/api/core";
import Toolbar from "./components/Toolbar";
import LibraryBrowser from "./components/LibraryBrowser";
import SongEditor from "./components/SongEditor";
import ServicePlan from "./components/ServicePlan";
import LivePreview from "./components/LivePreview";
import { useKeyboardShortcuts } from "./hooks/useKeyboardShortcuts";

interface ServiceItem {
  id: string;
  title: string;
  itemType: string;
}

interface SlideThumb {
  id: string;
  text: string;
  isActive: boolean;
}

function App() {
  const [version, setVersion] = useState<string>("");
  const [selectedSongId, setSelectedSongId] = useState<string | null>(null);
  const [isNewSong, setIsNewSong] = useState(false);
  const [refreshTrigger, setRefreshTrigger] = useState(0);

  const [isLive, setIsLive] = useState(false);
  const [isBlack, setIsBlack] = useState(false);
  const [previewText, setPreviewText] = useState("");
  const [liveText, setLiveText] = useState("");
  const [slides, setSlides] = useState<SlideThumb[]>([]);
  const [activeSlideIndex, setActiveSlideIndex] = useState(-1);
  const [serviceItems] = useState<ServiceItem[]>([]);
  const [selectedServiceIndex, setSelectedServiceIndex] = useState(-1);

  useEffect(() => {
    invoke<string>("get_app_version").then(setVersion);
  }, []);

  function handleNewSong() {
    setSelectedSongId(null);
    setIsNewSong(true);
  }

  function handleSelectSong(id: string) {
    setSelectedSongId(id);
    setIsNewSong(false);
  }

  function handleSaved() {
    setIsNewSong(false);
    setRefreshTrigger((n) => n + 1);
  }

  function handleDeleted() {
    setSelectedSongId(null);
    setIsNewSong(false);
    setRefreshTrigger((n) => n + 1);
  }

  function handleCancel() {
    if (isNewSong) {
      setIsNewSong(false);
      setSelectedSongId(null);
    }
  }

  const handleGoLive = useCallback(() => {
    if (previewText) {
      setLiveText(previewText);
      setIsLive(true);
      setIsBlack(false);
    }
  }, [previewText]);

  const handleBlackScreen = useCallback(() => {
    setIsBlack((b) => !b);
  }, []);

  const handleClearOutput = useCallback(() => {
    setLiveText("");
    setIsLive(false);
    setIsBlack(false);
  }, []);

  const handleNextSlide = useCallback(() => {
    if (slides.length === 0) return;
    const next = Math.min(activeSlideIndex + 1, slides.length - 1);
    setActiveSlideIndex(next);
    setPreviewText(slides[next].text);
  }, [slides, activeSlideIndex]);

  const handlePrevSlide = useCallback(() => {
    if (slides.length === 0) return;
    const prev = Math.max(activeSlideIndex - 1, 0);
    setActiveSlideIndex(prev);
    setPreviewText(slides[prev].text);
  }, [slides, activeSlideIndex]);

  const handleSelectSlide = useCallback(
    (index: number) => {
      setActiveSlideIndex(index);
      if (slides[index]) {
        setPreviewText(slides[index].text);
      }
    },
    [slides],
  );

  const handleNewService = useCallback(() => {
    setSlides([]);
    setActiveSlideIndex(-1);
    setPreviewText("");
    handleClearOutput();
  }, [handleClearOutput]);

  const handleSearch = useCallback(() => {
    const input = document.querySelector<HTMLInputElement>(".search-input");
    input?.focus();
  }, []);

  const handleSaveService = useCallback(() => {
    // placeholder — service persistence comes in M7
  }, []);

  const handleOpenService = useCallback(() => {
    // placeholder — service persistence comes in M7
  }, []);

  const shortcutHandlers = useMemo(
    () => ({
      onGoLive: handleGoLive,
      onNextSlide: handleNextSlide,
      onPrevSlide: handlePrevSlide,
      onBlackScreen: handleBlackScreen,
      onClearOutput: handleClearOutput,
      onNewSong: handleNewSong,
      onSearch: handleSearch,
      onSaveService: handleSaveService,
      onOpenService: handleOpenService,
    }),
    [
      handleGoLive,
      handleNextSlide,
      handlePrevSlide,
      handleBlackScreen,
      handleClearOutput,
      handleSearch,
      handleSaveService,
      handleOpenService,
    ],
  );

  useKeyboardShortcuts(shortcutHandlers);

  return (
    <div className="app">
      <Toolbar
        version={version}
        isLive={isLive}
        onGoLive={handleGoLive}
        onBlackScreen={handleBlackScreen}
        onClearOutput={handleClearOutput}
        onNewService={handleNewService}
        onOpenService={handleOpenService}
        onSaveService={handleSaveService}
      />
      <main className="app-main">
        <div className="panel library-panel">
          <LibraryBrowser
            selectedSongId={selectedSongId}
            onSelectSong={handleSelectSong}
            onNewSong={handleNewSong}
            refreshTrigger={refreshTrigger}
          />
        </div>
        <div className="panel editor-panel">
          <SongEditor
            songId={selectedSongId}
            isNew={isNewSong}
            onSaved={handleSaved}
            onDeleted={handleDeleted}
            onCancel={handleCancel}
          />
        </div>
        <div className="panel service-panel">
          <ServicePlan
            items={serviceItems}
            selectedIndex={selectedServiceIndex}
            onSelectItem={setSelectedServiceIndex}
          />
        </div>
      </main>
      <footer className="app-footer">
        <LivePreview
          previewText={previewText}
          liveText={liveText}
          isLive={isLive}
          isBlack={isBlack}
          slides={slides}
          activeSlideIndex={activeSlideIndex}
          onSelectSlide={handleSelectSlide}
          onGoLive={handleGoLive}
          onClear={handleClearOutput}
          onNextSlide={handleNextSlide}
          onPrevSlide={handlePrevSlide}
        />
      </footer>
    </div>
  );
}

export default App;
