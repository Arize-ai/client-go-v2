# Changelog

## [0.28.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.27.0...arize-go-sdk-v2/v0.28.0) (2026-12-22)


### 🎁 New Features

* **api:** promote Projects REST operations to stable ([#100188](https://github.com/Arize-ai/arize/issues/100188)) ([f2234de](https://github.com/Arize-ai/arize/commit/f2234dea64b4ae4aeb700345eb9917f74b377682))
* **auth:** report EXPIRED status for expired API keys ([#98851](https://github.com/Arize-ai/arize/issues/98851)) ([0b90179](https://github.com/Arize-ai/arize/commit/0b901790b3083505127d982a2c73caa0ba6a8a8c))
* **sdk:** split span deletes into delete-by-IDs and delete-by-time-range calls ([#99131](https://github.com/Arize-ai/arize/issues/99131)) 
* **sdk:** promote unified Integrations client methods to Stable ([#99411](https://github.com/Arize-ai/arize/issues/99411)) ([40ff2f7](https://github.com/Arize-ai/arize/commit/40ff2f73433331bfe6d346ee72f9b32f9c0bbe95))
* **sdk:** split span deletes into delete-by-IDs and delete-by-time-range calls ([#99131](https://github.com/Arize-ai/arize/issues/99131)) ([f49fa9d](https://github.com/Arize-ai/arize/commit/f49fa9d45483ce398b9f6142317d058c9103a0d1))


### 🐛 Bug Fixes

* **spaces:** [2/5] align add-user errors and PATCH contracts ([#99782](https://github.com/Arize-ai/arize/issues/99782)) ([e7394b8](https://github.com/Arize-ai/arize/commit/e7394b8e14e70d2ad0ad5c9244400c160aafb2a1))

## [0.27.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.26.0...arize-go-sdk-v2/v0.27.0) (2026-12-11)


### ⚠️ BREAKING CHANGES

* **integrations:** the `aiintegrations` package and `Client.AIIntegrations` are removed. Use `client.Integrations`, which manages both LLM and agent integrations. See the [Integrations docs](https://arize.com/docs/api-clients/go/version-2/client-resources/integrations) for how to switch. ([#98637](https://github.com/Arize-ai/arize/pull/98637)) ([9418035](https://github.com/Arize-ai/arize/commit/9418035273ebdd492530a3468ed673dacb7918a2))

  ```go
  it, err := client.Integrations.CreateOpenAI(ctx, integrations.CreateOpenAIRequest{
      Name:   "my-openai",
      APIKey: "<provider-api-key>",
  })

  it, err = client.Integrations.Get(ctx, integrations.GetRequest{
      Integration: "my-openai", Type: integrations.IntegrationTypeLLM,
  })
  ```


### 🎁 New Features

* **resource restrictions:** `client.ResourceRestrictions` list, restrict, and unrestrict are now stable. ([#98689](https://github.com/Arize-ai/arize/pull/98689)) ([756684a](https://github.com/Arize-ai/arize/commit/756684af0608b22303d8131b61c733aeebd07309))
* **status:** promoted Alignment, Dashboards, Datasets, Entity tags, Evaluator templates, Experiments, Integrations, Monitors, Tags, and Webhooks operations from alpha to beta. ([#98389](https://github.com/Arize-ai/arize/pull/98389)) ([4eadecb](https://github.com/Arize-ai/arize/commit/4eadecbcee3c2706f9bf145a2be57f944b4a3ac8))
* **projects:** `projects.ListRequest` takes `ProjectType` to filter by application, harness, or experiment projects. ([#98353](https://github.com/Arize-ai/arize/pull/98353)) ([cd5002a](https://github.com/Arize-ai/arize/commit/cd5002a20eb92067939d7f33e000ada7d4d851bb))
* **spaces:** new `client.Spaces.ListUsers` lists a space's users and the roles that give them access. ([#73418](https://github.com/Arize-ai/arize/pull/73418)) ([fcd0fbf](https://github.com/Arize-ai/arize/commit/fcd0fbf28bf4e8558bb49a89c81f36fa388fb6b9))

## [0.26.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.25.1...arize-go-sdk-v2/v0.26.0) (2026-12-07)


### 🎁 New Features

* **alignment:** add the alignment sub-client to create, get and list alignment tasks, and to create and list alignment runs. ([#97675](https://github.com/Arize-ai/arize/issues/97675)) ([2dc4783](https://github.com/Arize-ai/arize/commit/2dc478343280eda28d8b1a75e16d521af896f68e))
* **integrations:** add Azure OpenAI provider. ([#97643](https://github.com/Arize-ai/arize/issues/97643)) ([8484f91](https://github.com/Arize-ai/arize/commit/8484f91abc13bc76b7d3eada874f0f279dd818cb))
* **integrations:** add client certificates (mTLS) on custom LLM integrations. ([#96270](https://github.com/Arize-ai/arize/issues/96270)) ([a5eb81d](https://github.com/Arize-ai/arize/commit/a5eb81d043abc688cc9d96114994c575eb43c7c4))
* **tasks:** Decision Judge tasks can target dataset experiments: set `Dataset` with required `ExperimentIDs`. `Project` and `Dataset` are mutually exclusive. ([#94383](https://github.com/Arize-ai/arize/issues/94383)) ([478a347](https://github.com/Arize-ai/arize/commit/478a34718e99e62d776776c144d31d7fcf9a3b41))
* **roles:** roles are promoted to stable. ([#96915](https://github.com/Arize-ai/arize/issues/96915)) ([6603e83](https://github.com/Arize-ai/arize/commit/6603e832b7ea2d2b6d6623ebcc1e180eb3ff3a33))

### 🐛 Bug Fixes

* **restricted-resources:** `Restrict` returns the restriction when the server responds `201` for a new restriction. Earlier versions return `nil` on a first-time restrict. ([#97540](https://github.com/Arize-ai/arize/issues/97540)) ([097173e](https://github.com/Arize-ai/arize/commit/097173ee375f9ab7f26fbc3c6786893f08978b26))

## [0.25.1](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.25.0...arize-go-sdk-v2/v0.25.1) (2026-10-14)


### 🐛 Bug Fixes

* **spaces:** return space organization IDs without changing filters ([#89713](https://github.com/Arize-ai/arize/issues/89713)) ([a95ed00](https://github.com/Arize-ai/arize/commit/a95ed00f704bb471428ec7b69b401567e9ce8354))

## [0.25.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.24.0...arize-go-sdk-v2/v0.25.0) (2026-10-12)


### 🎁 New Features

* adding preview truncation to list spans ([#89694](https://github.com/Arize-ai/arize/issues/89694)) ([71202f9](https://github.com/Arize-ai/arize/commit/71202f9163d0d1466cec70bb6d64bb8f23e47c85))
* support new Account Member UI Only Role ([#90249](https://github.com/Arize-ai/arize/issues/90249)) ([14f823c](https://github.com/Arize-ai/arize/commit/14f823c2bb258aabf578d48888b67fd7baa0253a))

## [0.24.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.23.0...arize-go-sdk-v2/v0.24.0) (2026-09-29)


### 🎁 New Features

* **datasets:** adding complex filter queries to list dataset examples ([#88160](https://github.com/Arize-ai/arize/issues/88160)) ([8d44e41](https://github.com/Arize-ai/arize/commit/8d44e41497a481d09a984d103fd4809a44d34a04))
* **experiments:** adding complex filter queries to list experiment runs ([#87925](https://github.com/Arize-ai/arize/issues/87925)) ([49b812a](https://github.com/Arize-ai/arize/commit/49b812a1adf4a90fa167609e9215f871c3c48ba2))
* **webhooks:** add full support for webhooks ([#87146](https://github.com/Arize-ai/arize/issues/87146)) ([f98f273](https://github.com/Arize-ai/arize/commit/f98f273058fbd38b28f68546d197e5bdcceae363))

## [0.23.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.22.0...arize-go-sdk-v2/v0.23.0) (2026-09-09)


### 🎁 New Features

* Add support for session annotations ([#84871](https://github.com/Arize-ai/arize/issues/84871)) ([084d0e1](https://github.com/Arize-ai/arize/commit/084d0e1c95810d3fb548af9f45d2ecec17cff0e7))
* **auth:** Add dashboard resource restrictions API (needs [#84566](https://github.com/Arize-ai/arize/issues/84566)) ([#84567](https://github.com/Arize-ai/arize/issues/84567)) ([ebd3224](https://github.com/Arize-ai/arize/commit/ebd32248bd2578948f45b165a31111f4c293aef1))
* Bump categorical annotation configuration limits ([#86027](https://github.com/Arize-ai/arize/issues/86027)) ([695581c](https://github.com/Arize-ai/arize/commit/695581c7e9d6c1397e7fed46fe2ceeeeee2a0dde))
* **traces:** Add trace and session record support in annotation queues ([01d7408](https://github.com/Arize-ai/arize/commit/01d74084d400d704572d8f52b5e275a423462a38))
* **integrations:** OAuth 2.0 client credentials ([#84887](https://github.com/Arize-ai/arize/issues/84887)) ([2b1e95a](https://github.com/Arize-ai/arize/commit/2b1e95a7b8f507122a6a96bd9850b95a34848844))
* **evaluators:** Add remote evaluator support ([#82177](https://github.com/Arize-ai/arize/issues/82177)) ([60f587b](https://github.com/Arize-ai/arize/commit/60f587bbad2fe01871fc5af53fb60673e141799d))


### 🐛 Bug Fixes

* Fix query-filter/query-mapping validation gaps ([#85343](https://github.com/Arize-ai/arize/issues/85343)) ([bfa8a6f](https://github.com/Arize-ai/arize/commit/bfa8a6fe3aa7e22622a7173fbbf0b0d4c5a3aa62))
* **security:** Track/fix various CVEs ([#84713](https://github.com/Arize-ai/arize/issues/84713)) ([c423855](https://github.com/Arize-ai/arize/commit/c4238559fce45c8db7db692382435d48b94c39ef))

## [0.22.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.21.0...arize-go-sdk-v2/v0.22.0) (2026-08-07)


### 🎁 New Features

* **api/v2:** pin eval tasks to a specific evaluator version ([#82056](https://github.com/Arize-ai/arize/issues/82056)) ([e3778c1](https://github.com/Arize-ai/arize/commit/e3778c1bcb3e95a546972470825bd4a672311361))
* **openapi:** [3/6] separate identity request and response schemas ([#82012](https://github.com/Arize-ai/arize/issues/82012)) ([5516255](https://github.com/Arize-ai/arize/commit/5516255a0a7e578634a281584fb6618155b96bc9))
* **openapi:** [4/6] separate prompt and integration request schemas ([#82013](https://github.com/Arize-ai/arize/issues/82013)) ([494f3d7](https://github.com/Arize-ai/arize/commit/494f3d733bfc634b25347d0e0548e2577518c7d0))
* **openapi:** [5/6] separate annotation and evaluator request schemas ([#82014](https://github.com/Arize-ai/arize/issues/82014)) ([cc76196](https://github.com/Arize-ai/arize/commit/cc76196e5391852a5396a75debbef5c5e469f07d))
* **spans:** add start_time/end_time to DELETE /v2/spans ([#82009](https://github.com/Arize-ai/arize/issues/82009)) ([e8f963b](https://github.com/Arize-ai/arize/commit/e8f963baf1a5cf69417891af493c814e7dbffcc1))


### 🐛 Bug Fixes

* **api/v2:** require classification_choices & default data_granularity on REST eval, regen SDKs [4/4] ([#79714](https://github.com/Arize-ai/arize/issues/79714)) ([9bd254d](https://github.com/Arize-ai/arize/commit/9bd254d978fb5c8dd8e17fdaab23158426a694db))

## [0.21.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.20.0...arize-go-sdk-v2/v0.21.0) (2026-08-04)


### 🎁 New Features

* Enable standalone experiments in the REST write and read paths ([#80940](https://github.com/Arize-ai/arize/issues/80940)) ([c017acd](https://github.com/Arize-ai/arize/commit/c017acd7a227a48d597f805ad45e8a0d9b9a0b51))

### 🐛 Bug Fixes

*  fix nullable field clearing in PATCH update wrappers ([#80972](https://github.com/Arize-ai/arize/issues/80972)) ([b4acc5e](https://github.com/Arize-ai/arize/commit/b4acc5ecdebbc92fc941a41158dbe072ce10615a))

## [0.20.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.19.0...arize-go-sdk-v2/v0.20.0) (2026-07-27)


### 🎁 New Features

* Make dataset id and dataset version id nullable in the REST API experiment response schema ([#80200](https://github.com/Arize-ai/arize/issues/80200)) ([2cd9eaf](https://github.com/Arize-ai/arize/commit/2cd9eaf5c9a15fa9db3ef2c6cd2d462b077efa32))
* **spaces:** add is_private field to REST API and SDKs ([#79702](https://github.com/Arize-ai/arize/issues/79702)) ([f2eb74b](https://github.com/Arize-ai/arize/commit/f2eb74b690231e9939a9f4da1446e349c87eed79))


### 🐛 Bug Fixes

* **cli:** reject CODE_EVALUATION tasks with multiple custom code evaluators ([#79880](https://github.com/Arize-ai/arize/issues/79880)) ([b10d1dd](https://github.com/Arize-ai/arize/commit/b10d1dda6549449d04b8f48681f374bd9fb9a747)), closes [#79853](https://github.com/Arize-ai/arize/issues/79853)
* **onlinetasks:** reject CODE_EVALUATION tasks with multiple custom code ([b10d1dd](https://github.com/Arize-ai/arize/commit/b10d1dda6549449d04b8f48681f374bd9fb9a747))

## [0.19.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.18.0...arize-go-sdk-v2/v0.19.0) (2026-07-22)


### 🎁 New Features

* **service-keys:** multi-space/multi-org support — OpenAPI + Go backend ([#76038](https://github.com/Arize-ai/arize/issues/76038)) ([d6dbeb5](https://github.com/Arize-ai/arize/commit/d6dbeb5db7f0d9f1316f8b7bca5989d0570de332))

## [0.18.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.17.0...arize-go-sdk-v2/v0.18.0) (2026-07-17)

### 🎁 New Features

* **datasets:** add update_examples function ([#78586](https://github.com/Arize-ai/arize/issues/78586)) ([103c8b1](https://github.com/Arize-ai/arize/commit/103c8b1f2ca97bf7ba8c44f2de283f83ff1373d3))


### 💫 Code Refactoring

* **openapi:** name response envelopes verb-first ([#79619](https://github.com/Arize-ai/arize/issues/79619)) ([98b129f](https://github.com/Arize-ai/arize/commit/98b129f5f947372b385c53bb87503578eb6cff3d))

---

## Migration notes — pre-release (`alpha`/`beta`) consumers only

Response types now read verb-first. If your code writes one of these type names, rename it; the call and behavior are unchanged.

| Package | Before | After |
|---|---|---|
| `aiintegrations` | `AIIntegrationList` | `ListAIIntegrations` |
| `annotationconfigs` | `AnnotationConfigList` | `ListAnnotationConfigs` |
| `annotationqueues` | `AnnotationQueueList` | `ListAnnotationQueues` |
| `annotationqueues` | `AnnotationQueueRecordList` | `ListAnnotationQueueRecords` |
| `annotationqueues` | `AnnotationQueueRecordCreate` | `CreateAnnotationQueueRecord` |
| `annotationqueues` | `AnnotationQueueRecordAnnotateResult` | `AnnotateAnnotationQueueRecord` |
| `annotationqueues` | `AnnotationQueueRecordAssignResult` | `AssignAnnotationQueueRecord` |
| `apikeys` | `APIKeyList` | `ListAPIKeys` |
| `auditlogs` | `AuditLogList` | `ListAuditLogs` |
| `datasets` | `DatasetList` | `ListDatasets` |
| `datasets` | `DatasetExampleList` | `ListDatasetExamples` |
| `datasets` | `DatasetExamplesInserted` | `InsertDatasetExamples` |
| `datasets` | `DatasetExamplesDeleteResult` | `DeleteDatasetExamples` |
| `evaluators` | `EvaluatorList` | `ListEvaluators` |
| `evaluators` | `EvaluatorVersionList` | `ListEvaluatorVersions` |
| `experiments` | `ExperimentList` | `ListExperiments` |
| `experiments` | `ExperimentRunsList` | `ListExperimentRuns` |
| `organizations` | `OrganizationList` | `ListOrganizations` |
| `projects` | `ProjectList` | `ListProjects` |
| `prompts` | `PromptList` | `ListPrompts` |
| `prompts` | `PromptVersionList` | `ListPromptVersions` |
| `resourcerestrictions` | `ResourceRestrictionList` | `ListResourceRestrictions` |
| `rolebindings` | `RoleBindingList` | `ListRoleBindings` |
| `roles` | `RoleList` | `ListRoles` |
| `spaces` | `SpaceList` | `ListSpaces` |
| `spans` | `SpanList` | `ListSpans` |
| `spans` | `SpanDeleteResult` | `DeleteSpans` |
| `tasks` | `TaskList` | `ListTasks` |
| `tasks` | `TaskRunList` | `ListTaskRuns` |
| `users` | `UserList` | `ListUsers` |

## [0.17.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.16.0...arize-go-sdk-v2/v0.17.0) (2026-07-17)

> **Minor release.** The v2 REST API standardization ([#78907](https://github.com/Arize-ai/arize/pull/78907)) is technically breaking, but **only affects endpoints/methods in `alpha` or `beta`** — all gated behind the pre-release opt-in and documented with a warning. **No stable surface changes.**

### ⚠ BREAKING CHANGES (pre-release only)

* **enums:** standardize all enum values to `SCREAMING_SNAKE_CASE` — AI integrations, prompts, evaluators, tasks, orgs, spaces, users, API keys, and roles ([#78718](https://github.com/Arize-ai/arize/issues/78718), [#78720](https://github.com/Arize-ai/arize/issues/78720), [#78721](https://github.com/Arize-ai/arize/issues/78721), [#78722](https://github.com/Arize-ai/arize/issues/78722)) ([b17b78d](https://github.com/Arize-ai/arize/commit/b17b78d6a68bf8a6e0736df251a73a9dc0c33cab))
* **types:** apply type-naming convention across dataset, org/space/user, access-control, and API-key/audit-log schemas ([#78740](https://github.com/Arize-ai/arize/issues/78740), [#79098](https://github.com/Arize-ai/arize/issues/79098), [#79101](https://github.com/Arize-ai/arize/issues/79101), [#79099](https://github.com/Arize-ai/arize/issues/79099)) ([b17b78d](https://github.com/Arize-ai/arize/commit/b17b78d6a68bf8a6e0736df251a73a9dc0c33cab))
* **openapi:** enforce verb-first `operationId` naming (`*ListResponse` → `List*Response`), incl. annotation-config & evaluator-version request schemas ([#79270](https://github.com/Arize-ai/arize/issues/79270), [#79433](https://github.com/Arize-ai/arize/issues/79433)) ([b17b78d](https://github.com/Arize-ai/arize/commit/b17b78d6a68bf8a6e0736df251a73a9dc0c33cab))
* **prompts:** `SetVersionLabels` now returns the full `PromptVersion` ([#79278](https://github.com/Arize-ai/arize/issues/79278)) ([b17b78d](https://github.com/Arize-ai/arize/commit/b17b78d6a68bf8a6e0736df251a73a9dc0c33cab))

### 🎁 New Features

* **api:** return `404` for list endpoints when the scoped resource is missing or inaccessible ([#79279](https://github.com/Arize-ai/arize/issues/79279)) ([b17b78d](https://github.com/Arize-ai/arize/commit/b17b78d6a68bf8a6e0736df251a73a9dc0c33cab))
* **openapi:** enforce naming conventions and extract shared nested schemas ([#79103](https://github.com/Arize-ai/arize/issues/79103)) ([b17b78d](https://github.com/Arize-ai/arize/commit/b17b78d6a68bf8a6e0736df251a73a9dc0c33cab))
* **spectral:** enforce lockstep naming and strict nested-schema lint rules ([#79280](https://github.com/Arize-ai/arize/issues/79280)) ([b17b78d](https://github.com/Arize-ai/arize/commit/b17b78d6a68bf8a6e0736df251a73a9dc0c33cab))

### 🐛 Bug Fixes

* **ci:** fix the OpenAPI lint check ([#78913](https://github.com/Arize-ai/arize/issues/78913)) ([b17b78d](https://github.com/Arize-ai/arize/commit/b17b78d6a68bf8a6e0736df251a73a9dc0c33cab))
* **openapi:** resolve follow-up gaps from the REST API audit ([#79440](https://github.com/Arize-ai/arize/issues/79440)) ([b17b78d](https://github.com/Arize-ai/arize/commit/b17b78d6a68bf8a6e0736df251a73a9dc0c33cab))

### ❔ Miscellaneous Chores

* promote pre-release stage from `alpha` to `beta` ([#78707](https://github.com/Arize-ai/arize/issues/78707)) ([b17b78d](https://github.com/Arize-ai/arize/commit/b17b78d6a68bf8a6e0736df251a73a9dc0c33cab))

---

## Migration notes — pre-release (`alpha`/`beta`) consumers only

The renames flow from the OpenAPI spec into the generated v2 client. In Go, **enum values are exposed as typed constants whose exported names are unchanged** (e.g. `apikeys.APIKeyStatusRevoked`, `users.UserRoleMember`, `tasks.TaskTypeTemplateEvaluation`) — the `SCREAMING_SNAKE_CASE` recasing happens in the underlying wire values, so code using the exported constants needs **no change**. **Public client method names are also unchanged** (e.g. `Users.Create`, `Tasks.List`, `Prompts.SetVersionLabels`). The same is true for `*List` type aliases (e.g. `datasets.DatasetList`, `users.UserList`) — the exported names stay; only the underlying generated struct was renamed to `List*Response`.

What consumers actually need to change:

**Exported types renamed / split:**

| Before | After |
|---|---|
| `apikeys.APIKeyCreated` | split into `apikeys.APIKey` (create/refresh result) and `apikeys.APIKeyRedacted` (list result) |
| `datasets.DatasetExampleCreate` | `datasets.CreateDatasetExampleInput` |
| `experiments.ExperimentRunCreate` | `experiments.ExperimentRunInput` |
| `prompts.PromptVersionLabels` | removed — see return-type change below |
| `organizations.OrganizationMembershipInput` | removed |

**Return-type change:** `Prompts.SetVersionLabels` now returns `*prompts.PromptVersion` (previously `*prompts.PromptVersionLabels`).

**Behavior change:** list endpoints now return `404` when the scoped resource is missing or inaccessible.

> ℹ️ At the wire level the API key `status` value changed `"deleted"` → `"REVOKED"`, but the exported constant `apikeys.APIKeyStatusRevoked` is unchanged, so typed-constant users are unaffected.

## [0.16.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.15.0...arize-go-sdk-v2/v0.16.0) (2026-07-10)


### 🎁 New Features

* **resource-restrictions:** add list functionality ([#77881](https://github.com/Arize-ai/arize/issues/77881)) ([191e331](https://github.com/Arize-ai/arize/commit/191e331db36a25a8f6d15741aac961a7e3763d20))
* **annotation-configs:** add update functionality ([#77839](https://github.com/Arize-ai/arize/issues/77839)) ([0fd2bf7](https://github.com/Arize-ai/arize/commit/0fd2bf78c9e11432b30bb106f202333f01d0ab8a))
* **annotation-configs:** splitting create function into functions per type ([#78082](https://github.com/Arize-ai/arize/issues/78082)) ([c7ec542](https://github.com/Arize-ai/arize/commit/c7ec542450d3c34a1a6724176e3705db4a7b1eee))
* **datasets:** add batched `delete_examples` ([#77136](https://github.com/Arize-ai/arize/issues/77136)) ([a430747](https://github.com/Arize-ai/arize/commit/a430747317a58f8fe6c8650856ebd5fb9ef25a56))

### 💫 Code Refactoring

* promote 5 endpoints from alpha to beta ([#77386](https://github.com/Arize-ai/arize/issues/77386)) ([64fd321](https://github.com/Arize-ai/arize/commit/64fd321a7be190ed1e91d4b0133122644e11d441))

## [0.15.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.14.0...arize-go-sdk-v2/v0.15.0) (2026-07-02)


### 🎁 New Features

* **audit-logs:** Paginated audit log retrieval for enterprise accounts ([#72292](https://github.com/Arize-ai/arize/issues/72292)) ([3a0a4d2](https://github.com/Arize-ai/arize/commit/3a0a4d28d8ee789ed72e1c6ce515c330d02782b1))
* **experiments:** pagination for experiment runs ([#76009](https://github.com/Arize-ai/arize/issues/76009)) ([fdafcb4](https://github.com/Arize-ai/arize/commit/fdafcb462ea9e95f45838e6f411b7199e3804bd6)), closes [#71230](https://github.com/Arize-ai/arize/issues/71230)


### 🐛 Bug Fixes

* add harness/remote evaluator support ([#77172](https://github.com/Arize-ai/arize/issues/77172)) ([743115c](https://github.com/Arize-ai/arize/commit/743115cc8c24227f6148371e34f4967ccafcb93c)), closes [#77058](https://github.com/Arize-ai/arize/issues/77058)

## [0.14.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.13.0...arize-go-sdk-v2/v0.14.0) (2026-06-23)


### 🎁 New Features

* promote annotation /annotate endpoints to beta + cap queue annotate array ([#75836](https://github.com/Arize-ai/arize/issues/75836)) ([d1bf960](https://github.com/Arize-ai/arize/commit/d1bf960076ff425d4f4cfd979ba2fa2976ab75b1))

## [0.13.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.12.0...arize-go-sdk-v2/v0.13.0) (2026-06-11)


### 🎁 New Features

* **api-keys:** add revoke support ([#74111](https://github.com/Arize-ai/arize/issues/74111)) ([c9ae02d](https://github.com/Arize-ai/arize/commit/c9ae02dc28114f35002e1c5494ff65ba7b4c3f3d))

### 💫 Code Refactoring

* **api-keys:** remove delete method ([#74111](https://github.com/Arize-ai/arize/issues/74111)) ([c9ae02d](https://github.com/Arize-ai/arize/commit/c9ae02dc28114f35002e1c5494ff65ba7b4c3f3d))

## [0.12.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.11.0...arize-go-sdk-v2/v0.12.0) (2026-06-10)


### 🐛 Bug Fixes

* **config:** prefix authorization header with Bearer ([#74619](https://github.com/Arize-ai/arize/issues/74619)) ([2998b8f](https://github.com/Arize-ai/arize/commit/2998b8f28fb111a52e894cd33a7559404d1ceb50))


### 💫 Code Refactoring

* rename API key status 'deleted' to 'revoked' across all layers ([#74367](https://github.com/Arize-ai/arize/issues/74367)) ([a1ef2c3](https://github.com/Arize-ai/arize/commit/a1ef2c3da703455c6e24c16525f58e146f018456))

## [0.11.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.10.0...arize-go-sdk-v2/v0.11.0) (2026-06-09)


### 🎁 New Features

* **experiments:** SDK support for appending experiment runs ([#72134](https://github.com/Arize-ai/arize/issues/72134)) ([f761a25](https://github.com/Arize-ai/arize/commit/f761a259acb04dd40ea489f1e8e1f09143d01ecb))
* **tasks:** add Tasks subclient with full CRUD and asynchronous run management ([#73875](https://github.com/Arize-ai/arize/issues/73875)) ([5b656c6](https://github.com/Arize-ai/arize/commit/5b656c6177bc5c3505a4ee0d194c938900233297))


### 💫 Code Refactoring

* **discriminated-unions:** unify handling via ValueByDiscriminator and remove AsXxx helpers ([#73729](https://github.com/Arize-ai/arize/issues/73729)) ([683b01d](https://github.com/Arize-ai/arize/commit/683b01d1e7e03f1ed6ff6b431245b77e441012db))

## [0.10.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.9.0...arize-go-sdk-v2/v0.10.0) (2026-06-02)


### 🎁 New Features

* add support for Users management ([#73532](https://github.com/Arize-ai/arize/issues/73532)) ([aeeaaf5](https://github.com/Arize-ai/arize/commit/aeeaaf55f21f81ab7fe01c4b40066f44606ace97))


### ❔ Miscellaneous Chores

* promote evaluators, role-bindings (CRUD), spans list, and users to BETA ([#73280](https://github.com/Arize-ai/arize/issues/73280)) ([ad1ee37](https://github.com/Arize-ai/arize/commit/ad1ee374872dd0d9afdbcccec1b74275b26d3a7c))

## [0.9.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.8.0...arize-go-sdk-v2/v0.9.0) (2026-06-02)


### 🎁 New Features

* add grace period support to API key refresh ([#73305](https://github.com/Arize-ai/arize/issues/73305)) ([34cb476](https://github.com/Arize-ai/arize/commit/34cb4766c9da9f881daf75a56807ae415d37080a))
* add Experiments subclient and API operations to SDK ([#73225](https://github.com/Arize-ai/arize/issues/73225)) ([4802109](https://github.com/Arize-ai/arize/commit/4802109eae0d8d676c00b223652458a737e32aea))
* **role-bindings:** add list support ([#73167](https://github.com/Arize-ai/arize/issues/73167)) ([b724a90](https://github.com/Arize-ai/arize/commit/b724a904ddd3e6f0ecbd0942c64888da9fad344b))


### 🐛 Bug Fixes

* set default pagination limit to 50 for all list operations ([#73195](https://github.com/Arize-ai/arize/issues/73195)) ([ac402f3](https://github.com/Arize-ai/arize/commit/ac402f37a099a09f0eee65952418509c89113ea2))

## [0.8.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.7.0...arize-go-sdk-v2/v0.8.0) (2026-05-29)


### 🎁 New Features

* Add Evaluators support ([#73226](https://github.com/Arize-ai/arize/issues/73226)) ([1b02ac8](https://github.com/Arize-ai/arize/commit/1b02ac8bd754ffb02cb07ba3439df2a66e48c4cc))
* Add Annotation Queues support ([#71421](https://github.com/Arize-ai/arize/issues/71421)) ([39a971e](https://github.com/Arize-ai/arize/commit/39a971ebec5a3235d85ea76a5084dd2530e5c79f))

## [0.7.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.6.0...arize-go-sdk-v2/v0.7.0) (2026-05-28)


### 🎁 New Features

* Add AI Integrations support ([#71415](https://github.com/Arize-ai/arize/issues/71415)) ([b1ccab6](https://github.com/Arize-ai/arize/commit/b1ccab60f7aaf9da296d39f2d470f0fdba07b0e9))
* Add datasets support ([#72996](https://github.com/Arize-ai/arize/issues/72996)) ([561eef6](https://github.com/Arize-ai/arize/commit/561eef62bb4e8790c46c215d3ce405e7449ab7f0))
* Add annotationconfigs support ([#71417](https://github.com/Arize-ai/arize/issues/71417)) ([91fef1f](https://github.com/Arize-ai/arize/commit/91fef1f67dcb9801c909edfd66136e302d3cfa0d))
* Support for project updates ([#72941](https://github.com/Arize-ai/arize/issues/72941)) ([6f3fb05](https://github.com/Arize-ai/arize/commit/6f3fb0525ae386fe57ff9a30234825e311c4c891))
* Add prompts support ([#72998](https://github.com/Arize-ai/arize/issues/72998)) ([1a3d5d3](https://github.com/Arize-ai/arize/commit/1a3d5d3b120b75037579c01ad71f7aaf80666dc0))


## [0.6.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.5.0...arize-go-sdk-v2/v0.6.0) (2026-05-27)


### 🎁 New Features

* add Roles client with List, Get, Create, Update, Delete and auto-generated Permissions namespace ([#71414](https://github.com/Arize-ai/arize/issues/71414)) ([4d33e77](https://github.com/Arize-ai/arize/commit/4d33e77cb7f94ab1c160e9dd617d4983b4df0dd3))
* add spaces subclient with full CRUD and membership operations ([#71416](https://github.com/Arize-ai/arize/issues/71416)) ([155eecb](https://github.com/Arize-ai/arize/commit/155eecb410d20c7960be9c5a8e6131d02a1a824f))


### 🐛 Bug Fixes

* raise AmbiguousNameError when multiple spaces share a name ([#72449](https://github.com/Arize-ai/arize/issues/72449)) ([6e71959](https://github.com/Arize-ai/arize/commit/6e71959db6b952aad77648532921355c028cfb98))

## [0.5.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.4.0...arize-go-sdk-v2/v0.5.0) (2026-05-20)


### 🎁 New Features

* accept resource names (not just IDs) across subclient request ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))
* **apikeys:** add CreateServiceKey method for creating service-scoped ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))
* **apikeys:** default List page size to 50 when limit is unspecified ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))
* **openapi:** extract inline enums for api_keys ([#71644](https://github.com/Arize-ai/arize/issues/71644)) ([4f91923](https://github.com/Arize-ai/arize/commit/4f9192351487624fb0eca3bbf90d4463bccb3e5b))
* **organizations:** add Delete, AddUser, and RemoveUser methods ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))
* **organizations:** return ErrNoUpdateFields when Update is called with ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))
* **spans:** add Annotate method for upserting human annotations on ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))


### 📚 Documentation

* document optional pointer fields and codify nil-behavior ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))
* add runnable examples programs for apikeys, organizations, ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))
* drop internal resolver references from public godocs ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))


### 💫 Code Refactoring

* collapse optional pointer fields to value types ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))
* **resourcerestrictions:** rename Create/Delete to ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))
* **sdk:** unify method signatures and request payload types across all subclients ([#72099](https://github.com/Arize-ai/arize/issues/72099)) ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))


### 🧪 Tests

* expand subclient coverage with default-limit, create-validation, ([52612cf](https://github.com/Arize-ai/arize/commit/52612cf9d495ee86ff2cd8b6f44e935d0c1ec27f))

## [0.4.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.3.0...arize-go-sdk-v2/v0.4.0) (2026-05-16)


### 🎁 New Features

* add organizations subclient with full CRUD support ([#71412](https://github.com/Arize-ai/arize/issues/71412)) ([22821e1](https://github.com/Arize-ai/arize/commit/22821e1aca1c137d51bc64d0e867cd2892b44666))
* add projects subclient with CRUD operations and tests ([#71413](https://github.com/Arize-ai/arize/issues/71413)) ([cd9b5f3](https://github.com/Arize-ai/arize/commit/cd9b5f3869225ba1be7db7e49795741a4a87e3cd))


### 💫 Code Refactoring

* remove sdkconfig dependency from apikeys, rolebindings, ([22821e1](https://github.com/Arize-ai/arize/commit/22821e1aca1c137d51bc64d0e867cd2892b44666))
* remove redundant package nouns from operation-scoped type names ([#71924](https://github.com/Arize-ai/arize/issues/71924)) ([fb02be3](https://github.com/Arize-ai/arize/commit/fb02be3217bc00462bdbdb4581617569111bc4f5))


### 🧪 Tests

* expand clients test coverage ([22821e1](https://github.com/Arize-ai/arize/commit/22821e1aca1c137d51bc64d0e867cd2892b44666))


### 🔀 Continuous Integration

* warm Go SDK pkg.go.dev proxy and canonicalize LICENSE ([#71950](https://github.com/Arize-ai/arize/issues/71950)) ([17798fe](https://github.com/Arize-ai/arize/commit/17798fe8fb906ceb4f8421db56851c2939cc532d))

## [0.3.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.2.0...arize-go-sdk-v2/v0.3.0) (2026-05-14)


### 🎁 New Features

* add spans subclient to Go SDK ([#71410](https://github.com/Arize-ai/arize/issues/71410)) ([c5dedb5](https://github.com/Arize-ai/arize/commit/c5dedb5c9aa3f6d05833585510ed0b51c3ee57ea))
* add API keys subclient ([#71411](https://github.com/Arize-ai/arize/issues/71411)) ([1d029f4](https://github.com/Arize-ai/arize/commit/1d029f48e3dd414f20e39ce0a0aa2e2c3da44d3f))
* create root package types ([#71411](https://github.com/Arize-ai/arize/issues/71411)) ([1d029f4](https://github.com/Arize-ai/arize/commit/1d029f48e3dd414f20e39ce0a0aa2e2c3da44d3f))


### 🐛 Bug Fixes

* add missing exported types in subclients ([#71411](https://github.com/Arize-ai/arize/issues/71411)) ([1d029f4](https://github.com/Arize-ai/arize/commit/1d029f48e3dd414f20e39ce0a0aa2e2c3da44d3f))

## [0.2.0](https://github.com/Arize-ai/arize/compare/arize-go-sdk-v2/v0.1.1...arize-go-sdk-v2/v0.2.0) (2026-05-14)


### 🎁 New Features

* add rolebindings subclient  ([#71409](https://github.com/Arize-ai/arize/issues/71409)) ([72e0dde](https://github.com/Arize-ai/arize/commit/72e0dde21a727ab3e32d8dc315674c7e7650c1b1))


### 🐛 Bug Fixes

* rename request types to remove `Body` prefix for naming consistency ([72e0dde](https://github.com/Arize-ai/arize/commit/72e0dde21a727ab3e32d8dc315674c7e7650c1b1))


### 📚 Documentation

* fix `InsecureSkipVerify` default in README ([f1e76e6](https://github.com/Arize-ai/arize/commit/f1e76e6a51274824bf409112a5eaf3acfd757c14))


### 💫 Code Refactoring

* convert tests to table-driven style ([#71774](https://github.com/Arize-ai/arize/issues/71774)) ([f1e76e6](https://github.com/Arize-ai/arize/commit/f1e76e6a51274824bf409112a5eaf3acfd757c14))

## [0.1.0](https://github.com/Arize-ai/arize/compare/client-go-v2/v0.1.0...client-go-v2/v0.0.0) (2026-05-12)


### 🎁 New Features

* add resource restrictions subclient ([#71408](https://github.com/Arize-ai/arize/issues/71408)) ([3c5ed49](https://github.com/Arize-ai/arize/commit/3c5ed499c0ba9322f5a9d50158cbd8d5739fab76))
* establish Go SDK v2 foundation and add core Arize Client ([#71407](https://github.com/Arize-ai/arize/issues/71407)) ([1999a82](https://github.com/Arize-ai/arize/commit/1999a82479d3f09b8bb472253aafa535cc394634))
* initialize foundational v2 Go SDK structure ([#71404](https://github.com/Arize-ai/arize/issues/71404)) ([c952ccc](https://github.com/Arize-ai/arize/commit/c952cccb62622373774f16bec4cf41e1ce018075))
