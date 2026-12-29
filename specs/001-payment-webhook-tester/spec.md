# Feature Specification: Payment Webhook Stress Tester

**Feature Branch**: `001-payment-webhook-tester`

**Created**: 2026-12-29

**Status**: Draft

**Input**: User description: "Payment Webhook Stress Tester: a command-line tester that acts as a fake payment provider, plus a minimal receiver to test it against, to confirm that a payment webhook endpoint handles duplicate, out-of-order, forged and burst events. Everything runs locally with invented data."

## Overview

Developers need to confirm that a payment webhook endpoint handles unreliable delivery correctly. The product has two components:

1. **Tester** (main deliverable): sends events, checks the resulting payment state and reports PASS or FAIL.
2. **Receiver** (test target): accepts events and stores payment state.

Users:

- **Developer**: runs the tester against their own endpoint and reads the results.
- **Reviewer**: clones the repository and reproduces the demo from the README.

## Clarifications

### Session 2026-12-29

- Q: Should the receiver's payment records survive when the receiver is restarted? → A: Yes, kept in a database server that the user runs.
- Q: Which database server should the receiver use? → A: PostgreSQL.
- Q: If the tester is given the wrong shared secret, should it stop before running any scenario? → A: Yes. It first sends one correctly signed `pending` event; on 401 it says the secret may be wrong and exits with code 2.
- Q: How should the user give the shared secret to the tester? → A: Through an environment variable only.

## User Scenarios & Testing *(mandatory)*

Each story maps to one tester scenario, named `duplicate`, `signature`, `out-of-order` and `burst`.

### User Story 1 - Duplicate delivery (Priority: P1)

A developer runs the duplicate scenario to confirm that redelivering a payment event never credits the payment twice.

**Why this priority**: Double crediting is the most costly delivery fault. This story, with the receiver, the report and the demo setting, is the minimum usable version.

**Independent Test**: Run only the duplicate scenario against the receiver with duplicate protection on (expect PASS), then off (expect FAIL).

**Acceptance Scenarios**:

1. **Given** a paid event was accepted, **When** it is sent again, **Then** the response is 200 and `total_credited` is unchanged.
2. **Given** a new payment, **When** 10 identical paid events are sent at the same time, **Then** the payment is credited exactly once.
3. **Given** the receiver has duplicate protection disabled, **When** the duplicate scenario runs, **Then** it reports FAIL with the expected and actual credited totals, and the tester exits with code 1.

---

### User Story 2 - Signature validation (Priority: P2)

A developer confirms that forged or altered events are rejected and have no effect.

**Why this priority**: An endpoint that accepts forged events lets anyone create credit.

**Independent Test**: Run only the signature scenario and check both the response codes and the payment state.

**Acceptance Scenarios**:

1. **Given** an event signed with the wrong secret, **When** it is sent, **Then** the response is 401 and no state changes.
2. **Given** an event with no signature, **When** it is sent, **Then** the response is 401 and no state changes.
3. **Given** a body changed after signing, **When** it is sent, **Then** the response is 401 and no state changes.

---

### User Story 3 - Out-of-order delivery (Priority: P3)

A developer confirms that late events never overwrite a final payment status.

**Why this priority**: Providers do not guarantee order, and a late event must not undo a completed payment.

**Independent Test**: Run only the out-of-order scenario and read the final payment state.

**Acceptance Scenarios**:

1. **Given** a paid event was accepted, **When** an earlier pending event for the same payment arrives, **Then** the response is 200, the status stays `paid` and `total_credited` is unchanged.
2. **Given** a payment is `paid`, **When** a failed event arrives, **Then** the response is 200 and the status and `total_credited` are unchanged.

---

### User Story 4 - Burst (Priority: P4)

A developer confirms that many different events arriving together are all processed correctly.

**Why this priority**: It exposes lost updates under load, after correctness for single payments is established.

**Independent Test**: Run only the burst scenario and read the state of every payment it created.

**Acceptance Scenarios**:

1. **Given** 50 new payments, **When** 50 different paid events are sent concurrently, **Then** each payment is credited exactly once and none is lost.

### Edge Cases

- Two different events (different `event_id`) both report `paid` for one payment: the second returns 200 and credits nothing.
- A `paid` event arrives for a `failed` payment: 200, status stays `failed`, nothing is credited.
- An `event_id` is reused with different content, including concurrently or after the payment is final: 409, no change.
- A request has both an invalid signature and an invalid payload: 401.
- A rejected request (400 or 401) carries an `event_id` that is later sent correctly: the later event is processed normally.
- Processing fails internally: 500, no partial update, and the same event can be delivered again and succeed.
- The target is unreachable or the configuration is invalid: the tester reports why and exits with code 2.
- A request times out or gets an unexpected response during a scenario: that scenario is FAIL, the actual result says why, and the remaining scenarios still run.
- The PostgreSQL server is unavailable when the receiver starts: the receiver reports why and does not start.
- The PostgreSQL server becomes unavailable while running: 500, no partial update.
- The shared secret environment variable is missing or empty: the tester names the variable and exits with code 2.
- The tester has the wrong shared secret: the check before the scenarios gets 401, the tester says the secret may be wrong, runs no scenario and exits with code 2.
- The selected scenario name does not exist: the tester lists the valid names and exits with code 2.

## Requirements *(mandatory)*

### Interface Contract

These are the required externally visible behaviors. Any endpoint tested by the tester must follow them.

**Submit event**: `POST /webhooks/payment`

| Field         | Rule                             |
|---------------|----------------------------------|
| `event_id`    | Required, non-empty text         |
| `payment_id`  | Required, non-empty text         |
| `status`      | `pending`, `paid` or `failed`    |
| `amount`      | Positive integer, in minor units |
| `currency`    | Three uppercase letters          |
| `occurred_at` | ISO 8601 date and time           |

Header `X-Signature`: hexadecimal HMAC-SHA256 of the raw request body, using a shared secret.

**Read state**: `GET /payments/{payment_id}` returns `payment_id`, `status` and `total_credited`. It exists for test verification only.

**Receiver responses**:

| Situation                              | Response                  |
|----------------------------------------|---------------------------|
| Accepted, duplicate or ignored late    | 200                       |
| Invalid payload                        | 400                       |
| Missing or invalid signature           | 401                       |
| Reused `event_id`, different content   | 409, no change            |
| Unknown payment on state read          | 404                       |
| Internal failure                       | 500, with no partial update |

### Business Rules

- **BR1**: A payment is credited only when it becomes `paid`, and only once.
- **BR2**: An `event_id` is processed at most once, including concurrent deliveries.
- **BR3**: `paid` and `failed` are final. Later events never change them.
- **BR4**: A missing or invalid signature is rejected and changes nothing.
- **BR5**: An invalid payload is rejected and changes nothing.

### Functional Requirements

Receiver:

- **FR-001**: The receiver MUST implement the interface contract and BR1 to BR5.
- **FR-002**: The receiver MUST verify the signature against the raw request body before acting on its content.
- **FR-003**: The receiver MUST provide a demo setting, off by default, that disables duplicate protection, meaning both the `event_id` check (BR2) and the once-only crediting guard (BR1). With it on, a redelivered paid event is credited again.
- **FR-004**: The receiver MUST warn visibly at startup when duplicate protection is disabled.
- **FR-016**: The receiver MUST keep payments and processed event records in a PostgreSQL server that the user runs, so they survive a receiver restart.

Tester:

- **FR-005**: Users MUST be able to run all scenarios or one selected scenario.
- **FR-006**: Users MUST be able to configure the target URL, and supply the shared secret through an environment variable only. The tester MUST NOT accept the secret as a command-line option.
- **FR-007**: The secret MUST never be printed, logged or committed to the repository.
- **FR-008**: Each run MUST use new event and payment IDs, so it can be repeated without resetting data.
- **FR-009**: For each scenario the tester MUST show name, PASS or FAIL, expected result, actual result and duration, followed by a summary.
- **FR-010**: A scenario MUST pass only if both the response codes and the resulting payment state match expectations.
- **FR-011**: The tester MUST exit with 0 when all selected scenarios pass, 1 when any fails, and 2 when it could not run (bad configuration, including a rejected shared secret, or unreachable target).
- **FR-012**: Requests MUST time out after 5 seconds by default, and the tester MUST NOT retry automatically.
- **FR-017**: Before running any scenario, the tester MUST send one correctly signed `pending` event with new IDs. If the response is 401, it MUST report that the shared secret may be wrong, run no scenario and exit with code 2.

Quality and delivery:

- **FR-013**: Logs MUST include `event_id`, `payment_id` and outcome, and MUST NOT include secrets or signatures. A rejected request whose IDs cannot be read logs the outcome with the IDs marked unknown.
- **FR-014**: Automated tests MUST cover every business rule and both the PASS and the FAIL outcome of each scenario.
- **FR-015**: The deliverables MUST include source code, automated tests and a README with purpose, setup, usage, sample PASS and FAIL output, and a section recording AI mistakes and how they were caught.

### Key Entities

- **Payment event**: one notification from the provider: `event_id`, `payment_id`, `status`, `amount`, `currency`, `occurred_at`. Many events may refer to one payment.
- **Payment**: the stored state of one payment: `payment_id`, `status`, `total_credited`.
- **Processed event record**: what the receiver remembers about an accepted `event_id`, enough to tell a duplicate from a conflicting reuse.
- **Scenario result**: name, PASS or FAIL, expected result, actual result and duration.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A full run of all scenarios finishes within 30 seconds on a developer laptop.
- **SC-002**: A new user can set up and run the demo within 10 minutes using only the README.
- **SC-003**: With duplicate protection on, all four scenarios pass. With it off, the duplicate scenario fails.
- **SC-004**: In the burst scenario, 50 of 50 payments are credited exactly once.
- **SC-005**: Ten consecutive full runs without resetting data give the same results.
- **SC-006**: Every business rule and every scenario's PASS and FAIL outcome has at least one automated test.
- **SC-007**: The shared secret and signatures appear nowhere in tester output, receiver logs or the repository.

## Assumptions

- The receiver also reads the shared secret from an environment variable.
- A developer's own endpoint follows the interface contract, including the state read; without it the tester cannot verify state.
- "Different content" for a reused `event_id` means any of the event's fields differs in value. Formatting and field order do not count.
- Unknown extra fields in an event are ignored.
- The amount credited is the `amount` of the event that first makes the payment `paid`.
- Status follows the order of arrival under BR3; `occurred_at` is validated but not used to reorder events.
- The user can run a PostgreSQL server locally; the README covers its setup, within the 10-minute limit of SC-002.
- Both components run on the same machine; the state read needs no authentication.
- With duplicate protection off, the results of scenarios other than duplicate are not guaranteed.

## Out of Scope

Real payment providers, real money or personal data, web UI, user accounts, refunds, currency conversion, cloud hosting, automatic retries, and performance benchmarking beyond the burst scenario.
