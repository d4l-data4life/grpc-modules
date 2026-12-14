# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `ParticipantCodeErrorReason` enum (research-pillars types): machine-readable reasons for participant-code errors, attached as `google.rpc.ErrorInfo` (HUB-6932).
- `pkg/utils/errorinfo`: helpers to attach (`Error`) and read (`ParticipantCodeReason`, `ClientCode`) these reasons without changing the gRPC code or message.

### Changed

### Deprecated

### Removed

### Fixed

### Security

## [v1.40.0] - 2026-11-04

### Changed

- Raise the minimum Go version to 1.27.
- upgrade dependencies
- pin dependencies in Dockerfile to keep a consistent version
- Regenerate the TypeScript code with ts-proto 2.18.3. 

## [v1.39.2] - 2026-11-03

### Added

- Add require field to exports for research pillars

## [v1.39.1] - 2026-10-08

### Added

- research-pillars: `code` (repeated `Coding`) on `Question` to carry FHIR `Questionnaire.item.code`

### Changed

- Bump actions for Node 24 runner compatibility

## [v1.39.0] - 2026-09-08

### Added

- research-pillars: `extra` Struct on `Client` and `UpsertClientRequest` for provider-specific client configuration (Line Systems baseUrl/realm/careSiteId)

## [v1.38.0] - 2026-09-01

### Added

- Support for `enableWhenExpression` for questions including support for variables

## [v1.37.0] - 2026-08-29

### Added

- `Uploads.GetTrackingEvents` returning a subject's BI tracking events with their batch context (Research Studio tracking-events screen)

## [v1.36.0] - 2026-08-26

### Added

- [research-pillars] FHIR service to host questionnaires under their URL

## [v1.35.0] - 2026-08-25

### Added

- [research-pillars] Endpoint for admins to unblock programs

## [v1.34.0] - 2026-08-17

### Added

- [types] Add src and alt to `QuestionImage`

## [v1.33.0] - 2026-07-09

### Added

- Add `version` field to `GetQuestionnaireRequest`

## [v1.32.1] - 2026-05-19

### Changed

- Rename `likert_scale` to `scale_likert`

## [v1.32.0] - 2026-05-18

### Added

- [research-pillars] `likert_scale` input type

## [v1.31.0] - 2026-05-18

### Added

- [research-pillars/static] `includeAllVersions` request flag for published questionnaire and program data retrieval.

## [v1.30.0] - 2026-05-13

### Removed

- `alt` property from `QuestionImage`

## [v1.29.1] - 2026-05-13

### Added

- `postal_code` input type

## [v1.29.0] - 2026-05-12

### Added

- `matrix` input type
- `country` input type
- `ListQuestionnaireVersions` and `GetReleasedQuestionnaire` (for versioned questionnaires).

## [v1.28.0] - 2026-05-05

### Added

- Support for question groups
- Support for question images and alt text

## [v1.27.0] - 2026-04-22

### Added

- Added support for question prepopulate property

## [v1.26.0] - 2026-03-12

### Added

- `list` input type

## [v1.25.0] - 2026-02-26

### Added

- `geo-location` input type

## [v1.24.0] - 2026-02-19

### Added

- [research-pillars] Access Tokens
- [research-pillars] Single participant code generation endpoint

## [v1.23.0] - 2026-02-03

### Added

- [research-pillars] Notifications

## [v1.22.3] - 2025-12-11

### Added

- [research-pillars] MessageReceived method

## [v1.22.2] - 2025-12-11

### Added

- [research-pillars] recipients to getMessage response

## [v1.22.1] - 2025-12-05

### Removed

- [research-pillars] Add `/api` or `/internal` prefix for REST paths (rollback)

## [v1.22.0] - 2025-12-05

### Added

- [research-pillars] Messages and Device Token

### Changed

- [research-pillars] Add `/api` or `/internal` prefix for REST paths

## [v1.21.0] - 2025-11-14

### Added

- [research-pillars] Added optional system to answerset of questionnaire for scoring purposes

## [v1.20.1] - 2025-11-05

### Fixed

- [research-pillars] Response type for updated GetSubjectData

## [v1.20.0] - 2025-11-05

### Changed

- [research-pillars] Moved GetSubjectDataRaw to GetSubjectData

## [v1.19.0] - 2025-09-25

### Changed

- Update to golang 1.25
- Update to correct TS dependencies
- Use alpine image to update to protoc v5

## [v1.18.0] - 2025-07-04

### Added

- [research-pillars] Added generic params map to GetStatistics

## [v1.17.0] - 2025-04-02

### Added

- [research-pillars] Add programName to proxy request
- [research-pillars] Clients Service

## [v1.16.0] - 2025-01-21

### Added

- [research-pillars] Delete user method

## [v1.15.0] - 2024-11-27

### Added

- [research-pillars] Image service

## [v1.14.0] - 2024-11-11

### Added

- [research-pillars] Add method to fetch single uploaded resource by ID

## [v1.13.0] - 2024-07-15

### Added

- [research-pillars] Add method to fetch all program related diffs

## [v1.12.1] - 2024-07-08

### Fixed

- [research-pillars] Add displays to GetProgramData endpoints

## [v1.12.0] - 2024-07-08

### Added

- [research-pillars] Displays endpoints

## [v1.11.0] - 2024-05-24

### Changed

- [research-pillars] download ticket request extended to include flags for FHIR and CSV

## [v1.10.0] - 2024-04-23

### Added

- [research-pillars] Add routines
- [research-pillars] Checks service

## [v1.9.0] - 2024-03-19

### Changed

- [research-pillars] Allow publishing of a study for testing

## [v1.8.0] - 2024-02-22

### Changed

- [research-pillars] Adjusted statistics endpoint to be more dynamic

## [v1.7.0] - 2024-02-07

### Added

- [research-pillars] statistics endpoint

## [v1.6.0] - 2024-02-02

### Added

- [research-pillars] utilities service with proxy endpoint for static api

## [v1.5.1] - 2023-12-11

### Changed

- [research-pillars] change consent version parameter type to int32

### Fixed

- [research-pillars] getProgamData doesnt return consents

## [v1.5.0] - 2023-12-08

### Added

- [research-pillars] Service for consents in api and static

## [v1.4.0] - 2023-12-04

### Added

- [research-pillars] endpoints to get download list and ticket

## [v1.3.0] - 2023-11-24

### Added

- [research-pillars] Service to fetch uploaded study data

## [v1.2.0] - 2023-11-13

### Added

- [research-pillars] endpoint to check name availability

## [v1.1.2] - 2023-09-11

### Fixed

- [research-pillars] standalone questionnaires need language parameter

## [v1.1.1] - 2023-09-11

### Fixed

- [research-pillars] standalone questionnaire type needs to be struct as it is FHIR

## [v1.1.0] - 2023-09-07

### Added

- [research-pillars] standalone surveys and questionnaires

## [v1.0.0] - 2023-09-04

### Added

- research-pillars
- utils for grpc server-to-server communication

[Unreleased]: https://github.com/d4l-data4life/grpc-modules/compare/v1.40.0...HEAD
[v1.40.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.39.2...v1.40.0
[v1.39.2]: https://github.com/d4l-data4life/grpc-modules/compare/v1.39.1...v1.39.2
[v1.39.1]: https://github.com/d4l-data4life/grpc-modules/compare/v1.39.0...v1.39.1
[v1.39.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.38.0...v1.39.0
[v1.38.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.37.0...v1.38.0
[v1.37.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.36.0...v1.37.0
[v1.36.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.35.0...v1.36.0
[v1.35.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.34.0...v1.35.0
[v1.34.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.33.0...v1.34.0
[v1.33.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.32.1...v1.33.0
[v1.32.1]: https://github.com/d4l-data4life/grpc-modules/compare/v1.32.0...v1.32.1
[v1.32.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.31.0...v1.32.0
[v1.31.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.30.0...v1.31.0
[v1.30.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.29.1...v1.30.0
[v1.29.1]: https://github.com/d4l-data4life/grpc-modules/compare/v1.29.0...v1.29.1
[v1.29.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.28.0...v1.29.0
[v1.28.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.27.0...v1.28.0
[v1.27.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.26.0...v1.27.0
[v1.26.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.25.0...v1.26.0
[v1.25.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.24.0...v1.25.0
[v1.24.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.23.0...v1.24.0
[v1.23.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.22.3...v1.23.0
[v1.22.3]: https://github.com/d4l-data4life/grpc-modules/compare/v1.22.2...v1.22.3
[v1.22.2]: https://github.com/d4l-data4life/grpc-modules/compare/v1.22.1...v1.22.2
[v1.22.1]: https://github.com/d4l-data4life/grpc-modules/compare/v1.22.0...v1.22.1
[v1.22.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.21.0...v1.22.0
[v1.21.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.20.1...v1.21.0
[v1.20.1]: https://github.com/d4l-data4life/grpc-modules/compare/v1.20.0...v1.20.1
[v1.20.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.19.0...v1.20.0
[v1.19.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.18.0...v1.19.0
[v1.18.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.17.0...v1.18.0
[v1.17.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.16.0...v1.17.0
[v1.16.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.15.0...v1.16.0
[v1.15.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.14.0...v1.15.0
[v1.14.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.13.0...v1.14.0
[v1.13.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.12.1...v1.13.0
[v1.12.1]: https://github.com/d4l-data4life/grpc-modules/compare/v1.12.0...v1.12.1
[v1.12.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.11.0...v1.12.0
[v1.11.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.10.0...v1.11.0
[v1.10.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.9.0...v1.10.0
[v1.9.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.8.0...v1.9.0
[v1.8.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.7.0...v1.8.0
[v1.7.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.6.0...v1.7.0
[v1.6.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.5.1...v1.6.0
[v1.5.1]: https://github.com/d4l-data4life/grpc-modules/compare/v1.5.0...v1.5.1
[v1.5.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.4.0...v1.5.0
[v1.4.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.3.0...v1.4.0
[v1.3.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.2.0...v1.3.0
[v1.2.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.1.2...v1.2.0
[v1.1.2]: https://github.com/d4l-data4life/grpc-modules/compare/v1.1.1...v1.1.2
[v1.1.1]: https://github.com/d4l-data4life/grpc-modules/compare/v1.1.0...v1.1.1
[v1.1.0]: https://github.com/d4l-data4life/grpc-modules/compare/v1.0.0...v1.1.0
[v1.0.0]: https://github.com/d4l-data4life/grpc-modules/releases/tag/v1.0.0
