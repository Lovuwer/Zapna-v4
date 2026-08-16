/** Imperative handle exposed by the app's ref-driven bottom sheets. */
export interface SheetHandle {
  present(): void;
  dismiss(): void;
}
