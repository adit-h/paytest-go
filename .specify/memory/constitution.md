<!--
Sync Impact Report
- Version change: unfilled template → 1.0.0 (initial adoption)
- Modified principles: none (first version)
- Added principles:
  I. Public API Compatibility
  II. Existing Service Boundaries
  III. Reversible Database Migrations
  IV. Established Test Suites
- Added sections: Project Context; Development Workflow and Quality Gates; Governance
- Removed sections: fifth principle slot from the template (four principles supplied)
- Follow-up TODOs:
  - TODO(TEST_COMMANDS): the repository has no tests yet; record the unit and integration
    test commands once they exist.
  - TODO(SERVICE_BOUNDARIES): the repository has no source code yet; record the boundaries
    once they exist.
-->

# paytest-go Constitution

## Core Principles

### I. Public API Compatibility

Changes MUST preserve the compatibility of every public API. The public API is any contract a
user or external program depends on, including exported Go identifiers, command-line flags and
exit codes, configuration formats, machine-readable output, and HTTP request or response shapes.

- Existing public contracts MUST NOT be removed, renamed, or changed in meaning.
- Additions MUST leave existing callers working without modification.
- A change that cannot meet these rules MUST NOT proceed unless this constitution is first
  amended to permit it.

**Rationale**: Users and scripts must be able to upgrade without rewriting their integrations.

### II. Existing Service Boundaries

Changes MUST follow the service boundaries already established in the repository.

- New behavior MUST be placed in the service or package that already owns that responsibility.
- Services MUST interact through their existing interfaces and MUST NOT reach into another
  service's internal code or data store.
- A new service or a moved boundary MUST be justified in the implementation plan and approved
  in review before work starts.

**Rationale**: Stable ownership keeps changes local and reviewable.

### III. Reversible Database Migrations

Every database migration MUST include a rollback plan, written before the migration is applied.

- The plan MUST give the steps or down-migration that restore the previous schema.
- The plan MUST state what data would be lost or need restoring, and how to restore it.
- If a migration cannot be reversed, the plan MUST say so and define the recovery procedure,
  such as restoring from a verified backup.

**Rationale**: A failed deployment must have a known way back.

### IV. Established Test Suites

The repository's established unit and integration test suites MUST be run and MUST pass before
a change is considered complete.

- Contributors MUST use the repository's own test commands and tooling, not a substitute.
- A suite that fails, is skipped, or cannot run MUST be reported with the reason. It MUST NOT be
  described as passing.
- While a suite does not exist, the change record MUST state that it is missing.

**Rationale**: Shared suites give every change the same verifiable standard.

## Project Context

paytest-go is a small webhook stress tester written in Go. As of 2026-12-29 the repository holds
no Go source, database migrations, or test suites. The principles above apply to each of these
from the moment it is introduced.

- TODO(TEST_COMMANDS): record the unit and integration test commands once they exist.
- TODO(SERVICE_BOUNDARIES): record the service boundaries once they exist.

## Development Workflow and Quality Gates

- Each implementation plan MUST state its effect on public APIs and service boundaries.
- Each plan or task list that includes a database migration MUST include its rollback plan.
- Each review MUST confirm the test results and compliance with every principle above.

## Governance

This constitution takes precedence over other development practices in this repository.

- **Amendments**: Changes MUST be made to this file, explain their reason, and be approved in
  review by a project maintainer.
- **Versioning**: MAJOR for removing or redefining a principle, MINOR for adding a principle or
  materially expanding guidance, PATCH for clarifications and wording.
- **Compliance**: Plans and reviews MUST check compliance. A violation MUST be corrected before
  the change is accepted, or the constitution amended first.

**Version**: 1.0.0 | **Ratified**: 2026-12-29 | **Last Amended**: 2026-12-29
