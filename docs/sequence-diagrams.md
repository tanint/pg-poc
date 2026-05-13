# Sequence Diagrams

## 1. CIT Charge Flow (3D Secure)

```mermaid
sequenceDiagram
    participant B as Browser
    participant JS as Omise.js
    participant S as Go Server
    participant O as Omise API
    participant V as Vault (vault.omise.co)
    participant 3DS as 3DS Page

    B->>JS: Enter card details + click "Pay"
    JS->>V: POST /tokens (card data)
    V-->>JS: token (tokn_test_xxx)
    JS->>B: Token received

    B->>S: POST /api/charge {token, amount}
    
    alt First time (no customer)
        S->>O: POST /customers {card: token}
        O-->>S: customer (cust_test_xxx)
        S->>S: Save customer_id to state.json
    else Customer exists
        S->>O: PATCH /customers/{id} {card: token}
        O-->>S: customer updated
    end

    S->>O: POST /charges {customer, amount, currency=THB, capture=true, return_uri, transaction_indicator=CIT}
    O-->>S: charge {id, status=pending, authorize_uri}
    S->>S: Save charge to state.json
    S-->>B: {charge_id, status, authorize_uri}

    B->>3DS: Redirect to authorize_uri
    Note over 3DS: Customer completes 3DS authentication
    3DS->>B: Redirect to return_uri (/result)

    B->>S: GET /api/charge/status?id=chrg_test_xxx
    S->>O: GET /charges/{id}
    O-->>S: charge {status=successful, card info}
    S->>S: Update charge status in state.json
    S-->>B: {status=successful, card, amount}

    Note over O,S: Async (seconds later)
    O->>S: POST /api/webhook {key: charge.complete}
    S->>S: Verify HMAC-SHA256 signature
    S->>S: Store event in memory
    S-->>O: 200 OK
```

## 2. MIT Charge Flow (Recurring)

```mermaid
sequenceDiagram
    participant B as Browser
    participant S as Go Server
    participant O as Omise API

    B->>S: POST /api/mit {amount}
    S->>S: Load customer_id from state.json
    S->>S: Load first CIT charge_id from state.json

    S->>O: POST /charges {customer, amount, currency=THB, capture=true, transaction_indicator=MIT, recurring_reason=standing_order, first_charge=chrg_test_xxx}
    O-->>S: charge {id, status=successful}
    Note over O,S: No authorize_uri (no 3DS)
    Note over O,S: Immediate success (not pending)

    S->>S: Save charge to state.json
    S-->>B: {charge_id, status=successful, authorize_uri=null}

    Note over B: UI validates:<br/>- No 3DS redirect<br/>- Immediate success<br/>- Variable amount accepted
```

## 3. Full Refund Flow

```mermaid
sequenceDiagram
    participant B as Browser
    participant S as Go Server
    participant O as Omise API

    B->>S: POST /api/refund {charge_id, amount=(empty)}
    S->>O: POST /charges/{id}/refunds {}
    O-->>S: refund {id, status=closed, amount, voided}

    S->>O: GET /charges/{id}
    O-->>S: charge {refunded_amount=full, refundable=false}

    S-->>B: {refund: {voided, amount, status}, charge: {refunded_amount, refundable=false}}

    Note over B: UI shows:<br/>- If voided=true → "Payment cancelled"<br/>- If voided=false → "Refund in progress"
```

## 4. Partial Refund Flow

```mermaid
sequenceDiagram
    participant B as Browser
    participant S as Go Server
    participant O as Omise API

    B->>S: POST /api/refund {charge_id, amount=50000}
    S->>O: POST /charges/{id}/refunds {amount=50000}
    O-->>S: refund {id, status=closed, amount=50000}

    S->>O: GET /charges/{id}
    O-->>S: charge {refunded_amount=50000, refundable=true}
    S-->>B: {refund, charge: {refundable=true}}

    Note over B: Remaining balance still refundable

    B->>S: POST /api/refund {charge_id, amount=100000}
    S->>O: POST /charges/{id}/refunds {amount=100000}
    O-->>S: refund {id, status=closed, amount=100000}

    S->>O: GET /charges/{id}
    O-->>S: charge {refunded_amount=150000, refundable=true}
    S-->>B: {refund, charge: {refunded_amount=150000}}

    Note over B: Multiple partials accumulate

    B->>S: POST /api/refund {charge_id, amount=999999}
    S->>O: POST /charges/{id}/refunds {amount=999999}
    O-->>S: error: refund exceeds remaining
    S-->>B: {error: "over-refund", code: ...}
```

## 5. Card Management Flow

```mermaid
sequenceDiagram
    participant B as Browser
    participant JS as Omise.js
    participant S as Go Server
    participant O as Omise API
    participant V as Vault

    Note over B: === List Cards ===
    B->>S: GET /api/cards
    S->>O: GET /customers/{id}
    O-->>S: customer {default_card}
    S->>O: GET /customers/{id}/cards
    O-->>S: cards list
    S-->>B: {cards: [...], default_card}

    Note over B: === Add Card ===
    B->>JS: Enter new card details
    JS->>V: POST /tokens
    V-->>JS: token
    B->>S: POST /api/cards {token}
    S->>O: PATCH /customers/{id} {card: token}
    O-->>S: customer updated
    S-->>B: {success, default_card}

    Note over B: === Set Default ===
    B->>S: PATCH /api/cards/{card_id}/default
    S->>O: PATCH /customers/{id} {default_card: card_id}
    O-->>S: customer {default_card: card_id}
    S-->>B: {success, default_card}

    Note over B: === Delete Card ===
    B->>S: DELETE /api/cards/{card_id}
    S->>O: DELETE /customers/{id}/cards/{card_id}
    O-->>S: {deleted: true}
    S->>O: GET /customers/{id}
    O-->>S: customer {default_card: (new default or null)}
    S-->>B: {deleted, new_default_card}

    Note over B: Verify: does default_card<br/>fall back to another card?
```

## 6. Webhook Event Verification

```mermaid
sequenceDiagram
    participant O as Omise
    participant S as Go Server
    participant API as Omise API
    participant M as Memory Store
    participant B as Browser

    Note over O,S: === Webhook Received ===
    O->>S: POST /api/webhook<br/>Body: {key: charge.complete, data: {object: charge, id: chrg_test_xxx, status: successful}}

    S->>S: Parse event payload
    S->>S: Extract charge ID from data

    Note over S,API: Event Verification (API lookup)
    S->>API: GET /charges/chrg_test_xxx
    API-->>S: charge {id, status: successful}
    Note over S: ✅ Charge exists + status matches → verified=true

    S->>M: Store event (verified=true)
    S-->>O: 200 OK

    Note over S,B: === UI Display ===
    B->>S: GET /api/webhook/events
    S->>M: Get all events
    S-->>B: [{event_type, verified, payload, ...}]
```

## 7. Idempotency Test (CLI)

```mermaid
sequenceDiagram
    participant CLI as idempotency_test.go
    participant O as Omise API

    CLI->>CLI: Generate unique idempotency key
    CLI->>O: POST /charges {params + Idempotency-Key: key_xxx}
    O-->>CLI: charge_1 {id: chrg_test_aaa}

    CLI->>O: POST /charges {same params + Idempotency-Key: key_xxx}
    O-->>CLI: Response ???

    alt Omise deduplicates
        Note over CLI,O: Same charge returned (chrg_test_aaa)<br/>✅ Safe to retry
    else Omise creates duplicate
        Note over CLI,O: New charge (chrg_test_bbb)<br/>⚠️ Need own dedup layer
    else Omise rejects
        Note over CLI,O: Error response<br/>⚠️ Need retry strategy
    end

    CLI->>CLI: Log finding
```

## 8. MIT After First Charge Refunded (Edge Case)

```mermaid
sequenceDiagram
    participant B as Browser
    participant S as Go Server
    participant O as Omise API

    Note over B,O: Step 1: Original CIT charge (chrg_test_aaa)
    B->>S: CIT charge flow (see diagram 1)
    S-->>B: charge successful

    Note over B,O: Step 2: Refund the first charge
    B->>S: POST /api/refund {charge_id=chrg_test_aaa}
    S->>O: POST /charges/chrg_test_aaa/refunds
    O-->>S: refund successful
    S-->>B: refund done

    Note over B,O: Step 3: Attempt MIT with refunded first_charge
    B->>S: POST /api/mit {amount=230000}
    S->>S: first_charge = chrg_test_aaa (refunded)
    S->>O: POST /charges {first_charge=chrg_test_aaa, transaction_indicator=MIT, ...}

    alt Omise accepts
        O-->>S: charge {status=successful}
        Note over B: ✅ first_charge reference survives refund
    else Omise rejects
        O-->>S: error
        Note over B: ⚠️ Need strategy:<br/>use latest successful charge<br/>or omit first_charge
    end

    S-->>B: result
```

## 9. Expired Card → Delete → Re-add Flow

```mermaid
sequenceDiagram
    participant B as Browser
    participant S as Go Server
    participant O as Omise API

    B->>S: POST /api/mit {amount}
    S->>O: POST /charges {customer, MIT params}
    O-->>S: charge {status=failed, failure_code=expired_card}
    S-->>B: {status=failed, failure_code=expired_card}

    Note over B: UI shows: "Card expired. Please add a new card."

    B->>B: User navigates to /cards
    B->>S: DELETE /api/cards/{expired_card_id}
    S->>O: DELETE /customers/{id}/cards/{card_id}
    O-->>S: deleted
    S->>O: GET /customers/{id}
    O-->>S: {default_card: (fallback or null)}
    S-->>B: {deleted, new_default_card}

    Note over B: User adds new card via card form
    B->>S: POST /api/cards {token}
    S->>O: PATCH /customers/{id} {card: token}
    O-->>S: customer updated
    S-->>B: success

    Note over B: User retries MIT with new card
    B->>S: POST /api/mit {amount}
    S->>O: POST /charges {customer, MIT params}
    O-->>S: charge {status=successful}
    S-->>B: success
```
