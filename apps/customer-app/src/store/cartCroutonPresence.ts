import { create } from 'zustand';

/**
 * Whether the floating cart pill is currently mounted and floating above the tab bar.
 * `CartPillHost` publishes it; `ZapnaTabBar` reads it to raise a shadow (dropping its
 * hairline) so the pill reads as a layer above the bar — the researched host arbiter
 * (Swiggy's HomeActivityViewModel crouton-visibility → bottom-nav shadow toggle).
 */
interface CartCroutonPresence {
  visible: boolean;
  setVisible: (visible: boolean) => void;
}

export const useCartCroutonPresence = create<CartCroutonPresence>((set) => ({
  visible: false,
  setVisible: (visible) => set((state) => (state.visible === visible ? state : { visible })),
}));
