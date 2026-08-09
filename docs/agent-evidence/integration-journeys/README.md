# Integration Journey Receipts

This directory accepts only sanitized `integration-journey-receipt.v1` files
written by `pnpm repo:journey:check --write-receipt`.

Receipts bind a green or blocked vertical journey to an exact source candidate.
They contain safe evidence references and server-issued identifiers only. Never
commit raw workbooks, credentials, authorization material, PII, payment data,
or provider payloads here.

CI accepts a green receipt only when its candidate is the checked head or every
later commit changes this receipt directory exclusively.
