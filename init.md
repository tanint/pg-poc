# POC: Omise Credit Card Integration

## Purpose

Validate Omise credit card integration flow for the Checkout service. Throwaway code — the deliverable is knowledge (confirmed API behaviors, edge cases, timing characteristics), not production code.

## Architecture

- Single Go HTTP server (API + static file server + webhook receiver)
- Light 3-tier layered structure: `omise/` (infrastructure) → `handler/` (transport) → `store/` (persistence)
- Static HTML + vanilla JS frontend (Omise.js for tokenization via custom form + `createToken()`)
- One process, one port, one cloudflared tunnel
- State persisted in `state.json` (customer ID + charge history)
- Cards always fetched live from Omise API
- Env vars: `OMISE_PUBLIC_KEY`, `OMISE_SECRET_KEY`, `BASE_URL`, `PORT`

## Project Structure

```
/
├── main.go                  (wiring: config, init dependencies, start server)
├── config/
│   └── config.go            (env loading, Config struct)
├── omise/
│   ├── client.go            (HTTP client: auth, request execution, logging)
│   ├── account.go           (GetAccount → *Account)
│   ├── customer.go          (CreateCustomer, GetCustomer, AttachCard, SetDefaultCard → *Customer)
│   ├── card.go              (ListCards, DeleteCard → *CardList, *CardDeleteResponse)
│   ├── charge.go            (CreateCharge, GetCharge → *Charge)
│   ├── refund.go            (CreateRefund → *Refund)
│   └── error.go             (Error type)
├── service/
│   ├── charge.go            (CIT orchestration: ensure customer → create charge)
│   ├── mit.go               (MIT orchestration: load state → build params → charge)
│   ├── refund.go            (Refund orchestration: create refund → fetch updated charge)
│   └── cards.go             (Card orchestration: list/add/delete/set-default)
├── handler/
│   ├── routes.go            (route registration, shared helpers)
│   ├── charge.go            (CIT + charge status handlers)
│   ├── mit.go               (MIT handler)
│   ├── refund.go            (refund + charges list handlers)
│   ├── cards.go             (card CRUD handlers)
│   └── webhook.go           (webhook receiver + in-memory event store)
├── store/
│   └── state.go             (state persistence: customer ID, charges → state.json)
├── static/
│   ├── shared.css           (shared styles)
│   ├── shared.js            (shared nav + state bar)
│   ├── checkout.html        (card form with Omise.js, amount input)
│   ├── result.html          (3DS return landing, charge status)
│   ├── cards.html           (saved cards: view, delete, set default, add new)
│   ├── mit.html             (MIT charge: amount input, charges default card)
│   ├── refund.html          (charge dropdown, amount input, shows voided flag)
│   └── webhooks.html        (event log of received webhooks)
├── docs/
│   └── sequence-diagrams.md (Mermaid sequence diagrams for all flows)
├── idempotency_test.go      (standalone CLI: test idempotency key behavior)
├── state.json               (persisted customer ID + charge history, auto-generated)
├── .env
├── .env.example
├── go.mod
├── CONTEXT.md
└── init.md
```

### Layer Responsibilities

| Layer | Package | Knows about |
|-------|---------|-------------|
| Config | `config/` | Environment variables, nothing else |
| Infrastructure | `omise/` | How to talk to Omise API. Typed methods, typed responses. No business logic |
| Business Logic | `service/` | Orchestrates flows. Calls omise + store. No HTTP knowledge |
| Persistence | `store/` | How to persist/retrieve state, no API knowledge |
| Transport | `handler/` | HTTP: parses requests, calls service, writes responses |
| Wiring | `main.go` | Connects all layers, starts server |

## Pages & Routes

### Pages

| Page | Path | Purpose |
|------|------|---------|
| Checkout | `/` | Card form via Omise.js `createToken()`, amount input, "Pay" button |
| Result | `/result` | 3DS return landing, shows charge status + failure code |
| Cards | `/cards` | List saved cards (last4, brand, expiry), delete, set default, add new card |
| MIT | `/mit` | Amount input, charges default card, shows immediate result |
| Refund | `/refund` | Charge dropdown (from state), amount input or "full", shows result + voided flag |
| Webhooks | `/webhooks` | Event log of received webhook events with verification status |

### API Routes

| Method | Path | Purpose |
|--------|------|---------|
| POST | `/api/charge` | Create customer (if needed) + CIT charge, returns authorize_uri |
| GET | `/api/return` | 3DS return handler, polls charge status |
| GET | `/api/cards` | Fetch cards from Omise |
| POST | `/api/cards` | Add new card (token → attach to customer) |
| DELETE | `/api/cards/{id}` | Delete card from customer |
| PATCH | `/api/cards/{id}/default` | Set card as default |
| POST | `/api/mit` | MIT charge against default card |
| POST | `/api/refund` | Create refund (full or partial) |
| POST | `/api/webhook` | Omise webhook receiver |

## Scope

### CIT (Customer Initiated Transaction)

Card charge with 3D Secure redirect flow.

**Happy path:**
1. Frontend creates token via Omise.js `createToken()`
2. Backend creates Omise Customer (saves card) if first time
3. Backend creates charge with `return_uri` (cloudflared URL) + `transaction_indicator=CIT` + `capture=true`
4. Frontend redirects to `authorize_uri` for 3DS
5. User returns to `/result` page
6. Backend polls GET /charges/{id} until status=successful
7. Webhook `charge.complete` arrives as secondary confirmation

**Failure scenarios (test in same flow):**
- `4111 1111 1114 0011` → `insufficient_fund`
- `4111 1111 1113 0012` → `stolen_or_lost_card`
- `4111 1111 1112 0013` → `failed_processing`
- `4111 1111 1111 0014` → `payment_rejected`
- `4111 1111 1119 0016` → `failed_fraud_check`
- `4111 1111 1118 0017` → `invalid_account_number`
- `4111 1111 1115 0002` → 3DS enrollment failure
- `4111 1111 1114 0003` → 3DS validation failure

### MIT (Merchant Initiated Transaction)

Recurring charge with saved card, variable amount, no 3DS.

**Happy path:**
1. POST /charges with `customer`, `amount` (variable), `currency=THB`, `transaction_indicator=MIT`, `recurring_reason=standing_order`, `first_charge` (auto-selected from state), `capture=true`
2. No `return_uri`, no 3DS
3. Response is immediate: status=successful, no authorize_uri

**Test cases:**
- Variable amounts: charge different amounts from first CIT (500, 1500, 2300, 10000 THB)
- MIT after first_charge is refunded: refund the original CIT, then attempt MIT — observe behavior
- Failure cards: same failure cards as CIT, verify immediate failed status (no pending)

### Refund

Full refund, partial refund, and void detection.

**Full refund:**
1. POST /charges/{id}/refunds with full amount
2. Verify: `status=closed`, `refunded_amount` equals charge amount, `refundable=false`

**Partial refund:**
1. POST /charges/{id}/refunds with partial amount
2. Verify: remaining balance still refundable
3. Multiple partial refunds accumulate correctly
4. Cannot refund more than remaining (expect error)

**Void detection:**
1. Refund immediately after charge creation (same script execution)
2. Check `voided` flag on refund object
3. Document test mode behavior (may always void, may never void)

**Rules to validate:**
- Max 15 partial refunds per charge
- 365-day refund window
- Over-refund returns error

### Card Management

- Add new card (token creation + attach to existing customer)
- List cards (last4, brand, expiry)
- Delete card
- Set default card
- Verify: after deleting default card, does another card auto-promote to default?
- On `expired_card` MIT failure: delete card, show error to user

### Webhook

- Receive `charge.complete` after 3DS CIT completion
- Event Verification: fetch charge via API to confirm authenticity (Omise-recommended approach)
- Log events to terminal + in-memory store for UI display
- Return 200 OK immediately

### Idempotency (standalone CLI script)

- Send same charge request twice with identical idempotency key header
- Observe: does Omise deduplicate, or create two charges?
- Document finding for production architecture

## State File Schema

```json
{
  "customer_id": "cust_test_xxx",
  "charges": [
    {
      "id": "chrg_test_xxx",
      "amount": 150000,
      "type": "CIT",
      "status": "successful",
      "created_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

## Key Parameters

| Parameter | Value | Notes |
|-----------|-------|-------|
| transaction_indicator | `CIT` or `MIT` | |
| recurring_reason | `standing_order` | Variable amount only, no `subscription` |
| first_charge | Auto from state | Links MIT to original CIT |
| return_uri | Cloudflared tunnel URL + `/api/return` | CIT only |
| capture | `true` always | No authorize-then-capture |
| currency | `THB` | Only currency |
| Amount | Satang (1 THB = 100) | e.g., 1500.00 THB = 150000 |
| API version | `Omise-Version: 2019-05-29` | |

## Out of Scope

- Multi-currency
- `subscription` recurring type (fixed amount)
- Authorize-then-capture (two-step)
- Webhook retry behavior testing
- Webhook HMAC signature verification (Omise doesn't expose signing secret; using Event Verification instead)
- MIT webhook event testing
- Non-default card charging (MIT always uses default; user manages default via card list)
- PCI-compliant iframe integration (using custom form for POC convenience)
- Production error handling, logging, or architecture patterns

## Success Criteria

1. CIT charge completes after 3DS (browser flow works end-to-end)
2. MIT charge succeeds immediately without 3DS, with variable amounts
3. MIT after first_charge refunded — behavior documented
4. Full and partial refunds process correctly
5. Void flag (`voided`) observable and distinct from refund
6. Failure codes map correctly for both CIT and MIT
7. Card lifecycle works: add, list, delete, set default, default fallback after deletion
8. Webhook event verification works (events verified via API lookup)
9. Idempotency key behavior documented
10. `expired_card` → delete card flow works

## Subtasks

### 1. Project setup + Omise HTTP client

- Go module at workspace root
- HTTP Basic Auth with secret key
- Base URL config (api.omise.co / vault.omise.co)
- Request/response logging
- Error response parsing
- Env loading from `.env`
- Verify connectivity: GET /account

### 2. CIT charge flow with 3D Secure + failure testing

- Checkout page with Omise.js card form
- Token creation → Customer creation → CIT charge
- 3DS redirect via cloudflared tunnel
- Result page with charge status polling
- All failure test cards validated
- 3DS failure scenarios validated

### 3. MIT charge flow + failure testing

- MIT page with amount input
- Charge default card with `standing_order` + `first_charge`
- Variable amount validation
- MIT after first_charge refunded
- All failure test cards validated (immediate failure, no pending)

### 4. Refund flows + void detection

- Refund page with charge dropdown + amount input
- Full refund
- Partial refund (multiple, accumulation, over-refund error)
- Void detection (immediate refund, check `voided` flag)
- Document test mode void behavior

### 5. Card management

- Cards page: list, delete, set default, add new
- Verify default card fallback after deletion
- `expired_card` failure → delete card flow

### 6. Webhook receiver + event verification

- Webhook endpoint receives Omise events
- Event Verification via API lookup (fetch charge to confirm authenticity)
- Webhooks page shows event log
- Terminal logging
- `charge.complete` correlation with CIT flow

### 7. Idempotency test (standalone)

- CLI script: same charge twice with idempotency key
- Document Omise behavior

## References

- https://docs.omise.co/charges-api
- https://docs.omise.co/refunds-api
- https://docs.omise.co/customers-api
- https://docs.omise.co/api-testing
- https://docs.omise.co/api-webhooks
- https://docs.omise.co/how-to-implement-3-D-Secure
