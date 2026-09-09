# V5-003 prototype UI rules

## Reuse seam

Before UI work, run `npm run ui:list`. Treat that registry as the canonical interface for product controls. Reuse a listed primitive; when capability is missing, deepen the primitive in `components/ui.tsx` so every caller receives the fix.

`npm run ui:guard` is the completion criterion for primitive reuse. `dev`, `build`, and `typecheck` all invoke it. The guard rejects duplicate select, time-picker, slider, file-upload, tab, setup-progress, preview-frame, disclosure, choice-card, checkbox, switch, icon-set and primary/secondary-action implementations outside the canonical UI module.

## Motion seam

Motion for React (`motion/react`) is the animation engine. For animation work, follow `https://github.com/199-biotechnologies/motion-dev-animations-skill`: purposeful motion, transform/opacity for animated properties, direct manipulation that follows the pointer, spring physics for state/gesture feedback, and reduced-motion support.

Workspace route motion is owned by `app/page.tsx`. Onboarding route content motion is owned by `SetupStepTransition`; do not add a second page-level layout animation around it. Shared interaction motion such as tabs, selects, sliders, buttons and disclosures is owned by `components/ui.tsx`. Business/process progress animates only between real prototype snapshots.

Dependent UI controlled by another choice uses `ConditionalReveal`; do not hand-roll per-screen mount/unmount animation. Mutually exclusive visual choices use `ChoiceCard`, and ordinary boolean policy controls use `ToggleSwitch`. Preserve hidden values unless the domain explicitly invalidates them. Do not introduce a second animation or accessibility framework unless the canonical Motion + Base UI seam demonstrably cannot express the required interaction.

Time-of-day controls use `TimeSelect`; never expose `input[type="time"]` because its picker chrome differs by browser/OS. Standalone acknowledgements use `CheckboxField`. Unfamiliar policy/capacity concepts use `HelpTooltip` when a concise inline explanation materially improves understanding; its trigger must remain keyboard- and touch-accessible, not hover-only.

All interface icons go through the canonical `Icon` mapping in `components/ui.tsx`, backed by `lucide-react`. Feature/page code must not import Lucide directly, paste SVG path data, or create a local icon family. Deepen the canonical mapping once instead.

The permanent workspace's `Open / Busy / Paused` control is owned by `StoreModeControl`. Do not replace it with a bare select: operators must see what each mode changes before choosing it, and changes keep the canonical status/undo treatment.

Immediate visible new-order acknowledgement is owned by `OrderNotification`. Do not hand-roll route-specific toasts for the same event; keep the order number, acceptance state, navigation action, dismissal, live announcement and reduced-motion behavior behind that shared seam. Optional sound supplements this visible cue and never replaces it.

Setup progress is owned by the canonical `SetupProgressRail`. Do not recreate onboarding steppers, progress rails, numbered setup navigation, or breakpoint-specific alternatives in feature/page code. Desktop/tablet use the vertical rail; mobile presentation is the same primitive adapting horizontally.

File selection is owned by `FileUpload`; customer-store device chrome is owned by `PreviewFrame`. Never expose a browser-native file chooser or create a one-off phone/browser mockup in feature code. Deepen those primitives instead.

## Responsive and accessibility

`ViewportFitShell` in `app/page.tsx` + `app/style.css` owns setup-page density. Route every onboarding task through it; deepen that shell for new height/width cases instead of adding page-local viewport padding, top chrome, or competing setup shells. At ordinary laptop/desktop sizes the primary task and CTA should fit in one viewport whenever the task itself is not intrinsically long. Intrinsically long Review content uses normal document flow instead of a cramped nested scroller; only the explicit browser/phone `PreviewFrame` may own bounded scrolling because it represents the customer viewport. Tablet is a first-class density mode, not shrunk desktop.

Preserve 44px practical touch targets on tablet/mobile, keyboard semantics, focus return, and `prefers-reduced-motion`. Scrollable navigation/tabs remain scrollable without exposing decorative browser scrollbar chrome.
