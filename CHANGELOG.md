# Changelog

## Unreleased

- fix: release binaries are no longer built with coverage instrumentation; it was meant for e2e test builds only
- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.0.44

### Dependency updates

- github.com/cenkalti/backoff/v5 v5.0.3 (removed)
- github.com/klauspost/compress v1.20.5 → v1.21.0
- github.com/steadybit/extension-kit v1.13.4 → v1.13.7
- go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.72.0 → v0.73.0
- go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.47.0 → v1.48.0
- go.opentelemetry.io/proto/otlp v1.11.1 → v1.12.0
- golang.org/x/sys v0.50.0 → v0.51.0
- google.golang.org/genproto/* v0.0.0-20261202194610-22e8acf14972 → v0.0.0-20261208174415-ec42e8b014cb (2 modules)

## v1.0.43

- fix: requests to Dynatrace use the proxy configured in `HTTPS_PROXY`/`HTTP_PROXY`; the proxy setting described in the README was ignored before
- docs: the URLs to configure for Dynatrace Managed

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.19
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3

## v1.0.42

- fix: texts quote values and labels with double quotes instead of single quotes. This also changes the titles of the events sent to Dynatrace: update Dynatrace filters or alerts that match the old single-quoted titles
- fix: the check mode parameter is called "Check mode", like in the other checks
- fix: sentence case for all user-visible labels and the events sent to Dynatrace, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0

## v1.0.41

- build(deps): bump alpine from 3.24 to 3.25
- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: fail the maintenance window stop when the delete fails
- chore: stop passing the unused token to ghcr-cleanup (#170)
- fix: stopping a maintenance window reports an error if it can't be deleted

## v1.0.40

- build(deps): bump github.com/steadybit/extension-kit
- chore: remove invalid artifacthub.io/images annotation
- ci: CLA check with a GitHub App token (#164)
- ci: restart test environments without the deployer token (#167)
- ci: stop passing unused secrets to the shared workflow (#166)

## v1.0.39

- build(deps): bump the steadybit group with 3 updates

## v1.0.38

- chore(deps): bump golang.org/x/net to v0.62.0
- feat: show Fail early with the other check settings
- feat: the Problem check shows Fail early with the other check settings

## v1.0.37

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/extension-kit
- build(docker): build with golang:1.27-alpine to pick up Go patch releases

## v1.0.36

- build(deps): bump goreleaser/goreleaser from v2.18.2 to v2.18.3

## v1.0.35

- chore(deps): bump golang.org/x/net to v0.61.0
- chore(deps): update go toolchain to 1.27.2

## v1.0.34

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.0.33

- Add OpenTelemetry tracing support
- Refuse to start when a required parameter is set but empty
- Update dependencies

## v1.0.32

- build(deps): bump goreleaser/goreleaser from v2.18.0 to v2.18.1

## v1.0.31

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump goreleaser/goreleaser from v2.17.1 to v2.18.0

## v1.0.30

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.1

## v1.0.29

- chore(deps): bump steadybit kits and drop Go patch pin (#148)
- chore(deps): pin goreleaser build toolchain to go1.26.6
- chore(deps): use go-version-file, drop patch pin (go 1.26) (#147)

## v1.0.28

- feat: support filtering targets out of discovery

## v1.0.27

- chore(deps): update dependencies

## v1.0.26

- build(deps): bump goreleaser/goreleaser from v2.17.0 to v2.17.1

## v1.0.25

- Add a "Fail early" option to the problem check. When enabled (the default, matching the previous behavior), the check fails as soon as the condition is violated. When disabled, the check keeps collecting events for the whole duration and only fails at the end of the step. When failing at the end, the message uses past tense ("were found during the step") since the condition may have recovered by then.
- build(deps): bump github.com/jellydator/ttlcache/v3 from 3.4.0 to 3.4.1
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- build(deps): bump github.com/steadybit/event-kit/go/event_kit_api
- build(deps): bump github.com/steadybit/extension-kit
- build(deps): bump goreleaser/goreleaser from v2.16.0 to v2.17.0
- chore(deps): bump go to 1.26.5 (#144)
- chore: add Claude Code workflows (#134)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- ci: skip build on .trivyignore.yml-only changes [skip ci]
- feat(problem check): add fail early option (#137)
- fix(problem check): use past tense for fail-at-end message (#138)
- fix: URL-escape the `entitySelector` when querying Dynatrace problems, preventing query-parameter injection into the Dynatrace API (matches the existing escaping in the entities query)
- fix: escape entitySelector in Dynatrace problems query (#135)
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#145)

## v1.0.24

- build(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#130)

## v1.0.23

- build(deps): bump alpine from 3.23 to 3.24

## v1.0.22

- build(deps): bump goreleaser/goreleaser from v2.15.4 to v2.16.0
- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v1.0.21

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.0.20

- Bump Go to 1.26.3
- Update dependencies

## v1.0.19

- Bump Go to 1.26.2
- Update dependencies

## v1.0.18

- Bump Go to 1.25.9
- Support if-none-match for the extension list endpoint
- Update dependencies

## v1.0.17

- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v1.0.16

- Update dependencies

## v1.0.15

- Update dependencies

## v1.0.14

- Update dependencies

## v1.0.13

- Update dependencies^

## v1.0.12

- Make path to problems view configurable

## v1.0.11

- Support custom certificates

## v1.0.10

- Updated dependencies

## v1.0.9

- Updated dependencies
- Fix: entity selector needs to be url encoded

## v1.0.8

- Handle event requests asynchronously, to avoid blocking the agent
- Don't use entitySelector for events if the entity could not be found in Dynatrace
- Problem check should ignore empty strings as entity selector
- Don't log every event request
- Update dependencies

## v1.0.7

- update dependencies
- Use uid instead of name for user statement in Dockerfile

## v1.0.6

- Set new `Technology` property in extension description
- Update dependencies (go 1.23)

## v1.0.5

- Update dependencies (go 1.22)

## v1.0.4

 - Update dependencies

## v1.0.3

 - Update dependencies

## v1.0.2

 - Update dependencies
 - Fix warnings `Could not find step infos for step execution ...` in logs

## v1.0.1

 - Update dependencies

## v1.0.0

 - Initial release
