---
status: accepted
date: 2026-09-02
---

# Keep imported stock as source truth and overlay active commerce commitments

Supermarket stock-sheet imports remain source snapshots of the supermarket's inventory system. Zapna must not rewrite those source facts to represent customer Orders, because the next complete snapshot would overwrite that mutation and could silently resurrect quantity already committed to active Orders.

Zapna therefore owns a separate commerce movement/commitment record. Customer admission computes Sellable stock from the latest trusted imported stock, active Order-bound stock commitments, unreconciled Fulfilled stock movements, verified picker discrepancies, legal releases, and verified restocks/corrections. Creating an Order atomically creates its stock commitments. A legal pre-pick cancellation releases them. Successful fulfilment converts committed quantity into a Fulfilled stock movement rather than releasing it back to Sellable stock. A picker marking a line Unavailable reduces the Order and COD obligation but does not make the missing quantity sellable. Picked or rider-held goods return to Sellable stock only after a verified return/restock transition.

Recurring stock imports rebase against current active commitments, unreconciled Fulfilled stock movements, and verified discrepancy/correction state instead of clearing them. This lets a supermarket upload another complete export during the day without first mirroring every Zapna Order into its POS, while preventing committed or already-fulfilled quantity from being offered twice. A Fulfilled stock movement is retired only by an explicit verified reconciliation rule proving the source inventory now accounts for it; a coincidentally lower later stock value is insufficient proof.

## Consequences

- Catalog/import state and commerce/order state remain separate deep modules with a small seam between them.
- Cart state never reserves stock.
- Order admission is the atomic oversell-prevention point.
- Successful delivery transforms stock commitment into a Fulfilled stock movement; it does not increase Sellable stock.
- Customer catalog availability must use Sellable stock rather than raw imported stock once commerce is enabled.
- Future POS/ERP writeback or a verified operator reconciliation may retire Fulfilled stock movements only through an explicit reconciliation rule; it cannot be inferred from one coincidentally lower source snapshot.
