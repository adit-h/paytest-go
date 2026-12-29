# Contract: HTTP API

Implemented by the receiver. Any endpoint tested by the tester must follow it.

## `POST /webhooks/payment`

Header `X-Signature`: lowercase or uppercase hex HMAC-SHA256 of the raw request body, keyed with the shared secret.

```json
{
  "event_id": "evt_7K2Q...",
  "payment_id": "pay_9M4X...",
  "status": "paid",
  "amount": 1500,
  "currency": "USD",
  "occurred_at": "2026-12-29T10:15:00Z"
}
```

| Field         | Rule                                             |
|---------------|--------------------------------------------------|
| `event_id`    | String, 1 to 255 characters                      |
| `payment_id`  | String, 1 to 255 characters                      |
| `status`      | `pending`, `paid` or `failed`                    |
| `amount`      | Positive integer, minor units                    |
| `currency`    | Three uppercase letters                          |
| `occurred_at` | ISO 8601 date and time with `Z` or an offset     |

Unknown fields are ignored. Checks run in this order: signature, payload, stored state.

| Code | When                                          | Body                                                  |
|------|-----------------------------------------------|-------------------------------------------------------|
| 200  | Accepted, duplicate or ignored late event     | `{"outcome":"accepted"}`, `"duplicate"` or `"ignored"` |
| 400  | Invalid payload, or body over 16 KB           | `{"error":"invalid_payload"}`                         |
| 401  | Signature missing or wrong                    | `{"error":"invalid_signature"}`                       |
| 409  | `event_id` reused with different field values | `{"error":"event_conflict"}`                          |
| 500  | Internal failure; nothing was changed         | `{"error":"internal"}`                                |

The tester judges status codes and payment state, never the response body, so a developer's endpoint may return any body here.

## `GET /payments/{payment_id}`

For test verification only. No authentication.

| Code | Body                                                               |
|------|--------------------------------------------------------------------|
| 200  | `{"payment_id":"pay_9M4X...","status":"paid","total_credited":1500}` |
| 404  | `{"error":"not_found"}`                                            |
| 500  | `{"error":"internal"}`                                             |
