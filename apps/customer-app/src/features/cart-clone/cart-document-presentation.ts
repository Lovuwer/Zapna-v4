import { tokens } from '../../theme/tokens';

const DOCUMENT_HEAD = '<head>';

/**
 * Source-brand colours that survived in the captured document. The capture stays immutable;
 * this projection translates its palette into Zapna's semantic tokens for every Cart surface.
 */
const CART_CLONE_COLOR_REPLACEMENTS = [
  ['rgba(0,80,255,0)', tokens.color.tileBgTransparent],
  ['rgb(0, 80, 255)', tokens.color.accentInk],
  ['rgb(0,80,255)', tokens.color.accentInk],
  ['#ff5200', tokens.color.accentInk],
  ['#0050ff', tokens.color.accentInk],
  ['#0057ff', tokens.color.accentInk],
  ['#06399e', tokens.color.accentInk],
  ['#1ba672', tokens.color.savings],
  ['#282c3f', tokens.color.ink],
  ['#3d4152', tokens.color.ink],
  ['#686b78', tokens.color.ink2],
  ['#676a6d', tokens.color.ink2],
  ['#909197', tokens.color.ink2],
  ['#93959f', tokens.color.strike],
  ['#f0f0f5', tokens.color.grouped],
  ['#e9e9eb', tokens.color.divider],
  ['#ffffff', tokens.color.surface],
  ['#ffeede', tokens.color.tileBg],
  ['#eef6ff', tokens.color.tileSelected],
  ['#ffb608', tokens.color.primary],
] as const;

/** Applies the shared Zapna palette to any immutable captured checkout document. */
export function cloneDocumentWithZapnaColors(document: string): string {
  return CART_CLONE_COLOR_REPLACEMENTS.reduce(
    (result, [source, replacement]) =>
      result.replace(new RegExp(escapeRegExp(source), 'gi'), replacement),
    document
  );
}

const CART_CLONE_STYLE = `<style id="zapna-cart-presentation">
  /* Backstop for captured scripts that try to reattach a removed widget. */
  #de-tipping-widget-cart,
  [data-testid="cart-widget"]:has(#de-tipping-widget-cart),
  [role="group"][aria-label="Savings widget"],
  [data-testid="cart-widget"]:has([role="group"][aria-label="Savings widget"]),
  [data-testid="cart-widget"]:has([data-testid="cart-filler-widget-offer-text"]),
  [data-testid="cart-widget"]:has([data-testid="swiggy-one-widget-title"]),
  [aria-label^="Delivery in "],
  [data-testid="toggle-switch-container"][aria-label="Enable incognito mode"],
  [data-testid="maxx-saver-cart-tab-MAX_SAVER"] {
    display: none !important;
  }
  [data-testid="maxx-saver-cart-tabs"] > [role="group"] > [aria-hidden="true"] {
    display: none !important;
  }
  [data-testid="maxx-saver-cart-tab-INSTAMART"] {
    flex: 1 1 100% !important;
    flex-basis: 100% !important;
    width: 100% !important;
    max-width: none !important;
    background: ${tokens.color.chrome} !important;
    color: ${tokens.color.surface} !important;
    animation: none !important;
    transform: none !important;
    transition: none !important;
    box-shadow: none !important;
  }
</style>`;

const CART_CLONE_PRUNE_SCRIPT = `<script id="zapna-cart-prune">
  document.addEventListener('DOMContentLoaded', function () {
    function removeWidget(selector) {
      document.querySelectorAll(selector).forEach(function (node) {
        var widget = node.closest('[data-testid="cart-widget"]');
        (widget || node).remove();
      });
    }

    removeWidget('#de-tipping-widget-cart');
    removeWidget('[role="group"][aria-label="Savings widget"]');
    removeWidget('[data-testid="cart-filler-widget-offer-text"]');
    removeWidget('[data-testid="swiggy-one-widget-title"]');
    document
      .querySelectorAll('[aria-label^="Delivery in "]')
      .forEach(function (node) { node.remove(); });
    document
      .querySelectorAll(
        '[data-testid="toggle-switch-container"][aria-label="Enable incognito mode"]'
      )
      .forEach(function (node) { node.remove(); });
    document
      .querySelectorAll('[data-testid="maxx-saver-cart-tab-MAX_SAVER"]')
      .forEach(function (node) { node.remove(); });
    document
      .querySelectorAll(
        '[data-testid="maxx-saver-cart-tabs"] > [role="group"] > [aria-hidden="true"]'
      )
      .forEach(function (node) { node.remove(); });
  });
</script>`;

function escapeRegExp(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

export function cartClonePresentationDocument(document: string): string {
  const themed = cloneDocumentWithZapnaColors(document);

  return themed.replace(
    DOCUMENT_HEAD,
    DOCUMENT_HEAD + CART_CLONE_STYLE + CART_CLONE_PRUNE_SCRIPT
  );
}
