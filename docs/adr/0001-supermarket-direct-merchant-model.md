---
status: accepted
date: 2026-07-19
---

# Keep the supermarket as seller and direct payment recipient

For the one-outlet Phase 1 pilot, the supermarket owns inventory, is the legal seller, issues invoices, bears refund liability, and supplies its own Razorpay credentials. Zapna coordinates software state but never receives, holds, splits, settles, or pays out customer money; this deliberately avoids marketplace, submerchant, payout, TCS, and settlement scope until a future accepted commercial model reopens it.

## Consequences

- Razorpay attempts are scoped to the supermarket's secret reference and direct merchant account.
- COD and pay-at-pickup funds remain in supermarket custody; Zapna records operational custody/status only.
- Invoice numbering and legal identity belong to the supermarket.
- No Route, linked-account, split-transfer, payout, or Zapna settlement module is part of Phase 1.
