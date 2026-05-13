# Omise POC — Domain Context

## Glossary

| Term | Definition |
|------|-----------|
| CIT | Customer Initiated Transaction — a card charge requiring 3D Secure authentication, initiated by the cardholder in-session. |
| MIT | Merchant Initiated Transaction — a recurring charge against a saved card, no 3DS required. Used for usage-based billing with variable amounts. |
| Void | A refund issued before settlement. No funds were transferred; cancellation is instant. User-facing: "Payment cancelled" messaging. |
| Refund | A return of funds after settlement has occurred. Takes days to process. User-facing: "Refund in progress" messaging. |
| Standing Order | Omise recurring_reason for variable-amount billing. The only recurring type used — no fixed-price subscriptions. |
| First Charge | The original CIT charge ID linked to subsequent MIT charges via `first_charge` parameter. Improves issuer approval rates. Always exists because cards are saved on first purchase only. Auto-selected by backend (not user-facing). |
| Card Storage | Saving a card to an Omise Customer for future MIT. Always happens as a side effect of the first CIT purchase (save-on-first-purchase). Never saved without a transaction. |
| Default Card | The card Omise uses when no explicit card ID is passed on a charge. Falls back to another card on deletion until no cards remain. MIT always charges the default card. |
| Omise Customer | One-to-one mapping with an end-user. Holds multiple cards. Persisted in local state file across server restarts. |

## Domain Rules

- Billing is purely usage-based (variable amount). No fixed-price subscriptions.
- Currency is THB only (smallest unit: satang, 1 THB = 100 satang).
- Charges are always captured immediately (`capture=true`). No authorize-then-capture flow.
- Cards are saved only on first purchase (CIT). No save-without-purchase flow.
- Users can have multiple saved cards per Omise Customer.
- On `expired_card` failure: delete the card from Omise, prompt user to add a new card.
- Void vs refund distinction is user-facing (different messaging to customer).
- MIT relies on synchronous response only — no webhook dependency for MIT.
- MIT always charges the default card. User manages default via card list page.
- CIT uses both polling (user waits on page) and webhook (safety net for dropped sessions).
- Webhook verification uses Event Verification (API lookup) — Omise does not provide a signing secret in the dashboard.
- `first_charge` reference: POC must test MIT after the referenced first charge is refunded.
- Default card fallback: POC must verify Omise auto-promotes another card after deletion.
