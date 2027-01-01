<p align="center">
  <img src="https://raw.githubusercontent.com/mockarty/go-sdk/main/logo.svg" alt="Mockarty" width="400">
</p>

<h1 align="center">Go SDK</h1>

<p align="center">
  Official Go client library for <a href="https://mockarty.ru">Mockarty</a> — a multi-protocol mock server for HTTP, gRPC, MCP, GraphQL, SOAP, SSE, WebSocket, Kafka, RabbitMQ, and SMTP.
</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/mockarty/go-sdk"><img src="https://pkg.go.dev/badge/github.com/mockarty/go-sdk.svg" alt="Go Reference"></a>
  <a href="https://github.com/mockarty/go-sdk/blob/main/LICENSE"><img src="https://img.shields.io/github/license/mockarty/go-sdk" alt="License"></a>
</p>

## Installation

```bash
go get github.com/mockarty/go-sdk@v0.4.0
```

Use **Go 1.25 or later**. Go downloads the SDK dependencies listed in [go.mod](./go.mod).

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    mockarty "github.com/mockarty/go-sdk"
)

func main() {
    client := mockarty.NewClient("http://localhost:5770",
        mockarty.WithAPIKey("mk_your_api_key"),
        mockarty.WithNamespace("sandbox"),
    )

    // Create a mock using the fluent builder
    mock := mockarty.NewMockBuilder().
        ID("get-user").
        HTTP(func(h *mockarty.HTTPBuilder) {
            h.Route("/api/users/:id").
              Method("GET")
        }).
        Response(func(r *mockarty.ResponseBuilder) {
            r.Status(200).
              Header("Content-Type", "application/json").
              JSONBody(map[string]any{
                  "id":    "$.pathParam.id",
                  "name":  "$.fake.FirstName",
                  "email": "$.fake.Email",
              })
        }).
        Build()

    resp, err := client.Mocks().Create(context.Background(), mock)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Created mock: %s (overwritten: %v)\n", resp.Mock.ID, resp.Overwritten)
}
```

## Client Configuration

```go
client := mockarty.NewClient("http://localhost:5770",
    mockarty.WithAPIKey("mk_..."),           // API key authentication
    mockarty.WithNamespace("production"),     // Default namespace (default: "sandbox")
    mockarty.WithTimeout(10 * time.Second),  // HTTP timeout (default: 30s)
    mockarty.WithRetry(3, time.Second),      // Retry config with exponential back-off
    mockarty.WithHTTPClient(customClient),   // Custom HTTP client
    mockarty.WithLogger(slog.Default()),     // Custom structured logger
)
```

## API Reference

### Mocks

```go
// CRUD
resp, err := client.Mocks().Create(ctx, mock)
mock, err := client.Mocks().Get(ctx, "mock-id")
list, err := client.Mocks().List(ctx, &mockarty.ListMocksOptions{
    Namespace: "production",
    Tags:      []string{"users"},
    Limit:     20,
})
updated, err := client.Mocks().Update(ctx, "mock-id", mock)

// PATCH applies tags only — every other field is ignored by the server and
// comes back unchanged ("No updates applied"). Use Update for a full
// replacement (response, conditions, ...).
patched, err := client.Mocks().Patch(ctx, "mock-id", map[string]any{"tags": []string{"users"}})

err := client.Mocks().Delete(ctx, "mock-id")
err := client.Mocks().Restore(ctx, "mock-id")
err := client.Mocks().Purge(ctx, "mock-id")

// Batch operations
err := client.Mocks().BatchCreate(ctx, mocks)
err := client.Mocks().BatchDelete(ctx, ids)
err := client.Mocks().BatchRestore(ctx, ids)

// Logs and versions
logs, err := client.Mocks().Logs(ctx, "mock-id", &mockarty.LogsOptions{Limit: 50})
versions, err := client.Mocks().GetChain(ctx, "chain-id")

// Active plugin-supplied wire codecs for this namespace.
protocols, err := client.Mocks().ListPluginProtocols(ctx, "production")
```

### Namespaces

```go
err := client.Namespaces().Create(ctx, "production")
namespaces, err := client.Namespaces().List(ctx)
```

### Stores

```go
// Global store
store, err := client.Stores().GlobalGet(ctx)
err := client.Stores().GlobalSet(ctx, "counter", "42")
err := client.Stores().GlobalDelete(ctx, "key1")
err := client.Stores().GlobalDeleteMany(ctx, "key1", "key2") // multiple keys

// Chain store
store, err := client.Stores().ChainGet(ctx, "chain-id")
err := client.Stores().ChainSet(ctx, "chain-id", "status", "completed")
err := client.Stores().ChainDelete(ctx, "chain-id", "key")
err := client.Stores().ChainDeleteMany(ctx, "chain-id", "key1", "key2") // multiple keys
```

### Health

```go
health, err := client.Health().Check(ctx)
err := client.Health().Live(ctx)
err := client.Health().Ready(ctx)
```

### Collections & Performance

```go
collections, err := client.Collections().List(ctx)
result, err := client.Collections().Execute(ctx, "collection-id")
result, err = client.Collections().Execute(ctx, "collection-id", mockarty.WithRunAgainst(mockarty.RunAgainstMocks)) // run against Mockarty's own mocks (also accepted by ExecuteMultiple)

task, err := client.Perf().Run(ctx, &mockarty.PerfConfig{...})
err := client.Perf().Stop(ctx, "task-id")
results, err := client.Perf().Results(ctx)
```

### MCP client

Drive Mockarty's agent-facing tool surface programmatically over the admin
node's Model Context Protocol endpoint — list the tools the server exposes and
call them with typed arguments. The MCP client reuses the SDK client's server
URL + API key; tool licensing is enforced server-side. It handles the MCP
handshake, session, and both JSON and SSE response framing transparently.

```go
mcp := client.MCP()

tools, err := mcp.ListTools(ctx)          // discover available tools
res, err := mcp.CallTool(ctx, "list_mocks", map[string]any{})
fmt.Println(res.Text())                    // JSON result text
```

See `examples/mcp_client`.

### Agent tasks (submit-and-wait)

Dispatch a free-form task into Mockarty's autonomous agent network and block
for its result:

```go
task, err := client.AgentTasks().SubmitAndWait(ctx,
    &mockarty.AgentTask{Title: "audit", Prompt: "Fuzz the /users API and summarise"},
    2*time.Second)
// task.Result holds the finished output; errors.Is(err, mockarty.ErrAgentTaskFailed) on failure.
```

### Issue tracker (task automation)

Create/read/update/transition issues, comment, search, claim the next issue,
and manage projects/sprints — the full task-automation surface:

```go
it := client.IssueTracker()
iss, _ := it.CreateIssue(ctx, "", mockarty.Issue{"projectId": pid, "type": "bug", "title": "500 on /pay"})
_, _ = it.AddComment(ctx, "", iss["id"].(string), "repro attached")
_, _ = it.MoveIssue(ctx, "", iss["id"].(string), "in_progress", "")
_, _ = it.UpdateIssue(ctx, "", iss["id"].(string), mockarty.Issue{"type": "task"}) // filed as the wrong type? change it
next, _ := it.NextIssue(ctx, "", map[string]string{"assigneeId": me})
```

### Test Case Management (TCM)

Author cases, run them, poll case-runs, file defects, and manage folders +
attachments:

```go
tcm := client.TCM()
c, _ := tcm.CreateCase(ctx, "", mockarty.TCMObject{"folderId": fid, "name": "Checkout smoke"})
run, _ := tcm.RunCase(ctx, "", c["id"].(string), nil)
cr, _ := tcm.GetCaseRun(ctx, "", run["id"].(string))
if cr["status"] == "failed" {
    _, _ = tcm.CreateDefect(ctx, "", mockarty.TCMObject{"title": "checkout broke", "caseRunId": run["id"]})
}
```

The [TCM case workflow](./examples/tcm_case_steps/main.go) also saves structured
steps and custom fields, verifies PNG attachment bytes, and starts a manual run.
Set `MOCKARTY_SOURCE_CASE_ID` to a stable source identity so later creates
resolve to the same case; wait for an active run to finish before editing its
steps. Use a unique `MOCKARTY_CASE_NAME` if source cases share a title.

## Mock Builder

The fluent builder supports all Mockarty protocols:

```go
// HTTP mock
mock := mockarty.NewMockBuilder().
    ID("user-api").
    HTTP(func(h *mockarty.HTTPBuilder) {
        h.Route("/api/users/:id").
          Method("GET").
          HeaderCondition("Authorization", mockarty.AssertNotEmpty, nil)
    }).
    Response(func(r *mockarty.ResponseBuilder) {
        r.Status(200).JSONBody(map[string]any{"name": "$.fake.FirstName"})
    }).
    Build()

// gRPC mock
mock := mockarty.NewMockBuilder().
    ID("grpc-user").
    GRPC(func(g *mockarty.GRPCBuilder) {
        g.Service("UserService").Method("GetUser")
    }).
    Response(func(r *mockarty.ResponseBuilder) {
        r.JSONBody(map[string]any{"name": "John"})
    }).
    Build()

// OneOf responses (random or sequential)
mock := mockarty.NewMockBuilder().
    ID("flaky-service").
    HTTP(func(h *mockarty.HTTPBuilder) {
        h.Route("/api/data").Method("GET")
    }).
    OneOfConfig(mockarty.OneOfOrderRandom,
        func(r *mockarty.ResponseBuilder) { r.Status(200).JSONBody("ok") },
        func(r *mockarty.ResponseBuilder) { r.Status(500).Error("boom") },
    ).
    Build()

// Proxy mock
mock := mockarty.NewMockBuilder().
    ID("proxy").
    HTTP(func(h *mockarty.HTTPBuilder) {
        h.Route("/api/external").Method("GET")
    }).
    ProxyTo("https://real-api.example.com").
    Build()
```

## Protocol Clients

Drive the system under test directly from CI scripts. Each protocol client
captures every call as a TCM step (start/end/duration/status/payload
preview) so the external run shows a per-call timeline at the end:

- `protocols/grpc`     — JSON-shaped gRPC client with reflection / `.proto` file source
- `protocols/kafka`    — Produce / Consume on segmentio/kafka-go (pure Go)
- `protocols/rabbitmq` — Publish / Consume / DeclareQueue on amqp091-go (pure Go)
- `protocols/telemetry` — shared `Step` / `StepRecorder` / `ExternalRunsRecorder`

```go
import (
    "github.com/mockarty/go-sdk/externalruns"
    mgrpc "github.com/mockarty/go-sdk/protocols/grpc"
    "github.com/mockarty/go-sdk/protocols/telemetry"
)

runs, _ := externalruns.NewClient(adminURL, "sandbox", apiToken)
run, _ := runs.CreateRun(ctx, externalruns.CreateRunRequest{Name: "smoke", Framework: "go-test"})
defer runs.FinishRun(ctx, run.ID, externalruns.FinishRunRequest{})

rec := telemetry.NewExternalRunsRecorder(runs, run.ID); defer rec.Close()
conn, _ := mgrpc.Dial(ctx, "service:50051", mgrpc.WithRecorder(rec))
defer conn.Close()
var resp map[string]any
_ = conn.InvokeJSON(ctx, "acme.UserService/GetUser", map[string]any{"id": "u-42"}, &resp)
```

For selected CI jobs carrying `MOCKARTY_CI_CONTEXT`, use the main client's
`ExternalRuns().Report` with a finalized outcome, or `UploadAllureDir`, followed
by `CompleteGroup`. The incremental `externalruns.Client` write methods refuse
that private context before HTTP; they cannot submit a selected outcome one
partial step at a time. Ordinary lifecycle scripts remain available.

Full cross-language reference (Go / Python / Java side-by-side, every
protocol, options, classification rules, troubleshooting):
**[SDK Protocol Clients](https://mockarty.ru/docs/sdk-protocol-clients)**.

## Testing Helpers

Create a dedicated `test-ns` Space before running this example. In Go SDK
0.4.0, `SetupNamespaceT` creates the Space if needed and leaves existing
mocks intact. Upgrade from `v0.4.0-rc1` before using the helper in a shared
Space because that version could delete other mocks during cleanup.
Use `CreateMockT` with a unique ID to remove only the mock created by the test.

```go
func TestUserAPI(t *testing.T) {
    client := mockarty.NewClient("http://localhost:5770",
        mockarty.WithAPIKey(os.Getenv("MOCKARTY_API_KEY")),
        mockarty.WithNamespace("test-ns"),
    )

    id := "test-" + uuid.NewString() // github.com/google/uuid
    mock := client.CreateMockT(t, mockarty.NewMockBuilder().
        ID(id).
        Namespace("test-ns").
        HTTP(func(h *mockarty.HTTPBuilder) {
            h.Route("/api/users/1").Method("GET")
        }).
        Response(func(r *mockarty.ResponseBuilder) {
            r.Status(200).JSONBody(map[string]any{"id": "1", "name": "Test"})
        }).
        Build(),
    )
    // mock is auto-deleted when test ends
    _ = mock
}
```

## Fluent Tester DSL

For end-to-end tests that exercise multiple protocols, the
`tester` sub-package provides a fluent chain shaped after
JUnit + RestAssured + k6 — but driving any of Mockarty's nine
supported transports:

```go
import (
    "github.com/mockarty/go-sdk/tester"
    "github.com/mockarty/go-sdk/protocols/kafka"
)

func TestUserSignupFlow(t *testing.T) {
    tt := tester.New(tester.WithBaseURL("http://localhost:8080"))
    defer tt.Finish()

    tt.HTTP().POST("/signup").
        JSON(map[string]any{"email": "a@b.c"}).
        ExpectStatus(201).
        Extract("$.token", "token")

    tt.HTTP().GET("/me").
        Header("Authorization", "Bearer {{token}}").
        ExpectStatus(200).
        ExpectJSONPath("$.email", "a@b.c")

    kfk, _ := kafka.NewClient([]string{"localhost:9092"})
    tt.Kafka(kfk).Consume("user.signups").
        Max(1).
        ExpectMessageContains(0, "a@b.c")

    if !tt.OK() {
        t.Fatalf("%v", tt.Errors())
    }
}
```

Facets shipped: `HTTP()`, `Kafka(broker)`, `GRPC(client)`,
`GraphQL(endpoint)`, `RabbitMQ(broker)`, `SSE(endpoint)`,
`WebSocket(url)`, `SOAP(endpoint)`, `DB(conn)`. Each chain emits
one Allure step automatically (wrap the test with
`allure.WithTest(ctx, "...")` and the result file lands in
`$ALLURE_RESULTS_DIR`). Group calls with `.Wrap("name", fn)`,
retry with `.Eventually(within, interval, fn)`, fan-out with
`.Parallel(branchA, branchB)`.

See [`tester/doc.go`](./tester/doc.go) for the full vocabulary.

Upload a Tester chain as a TCM external run in one call:

```go
import (
    mockarty "github.com/mockarty/go-sdk"
    "github.com/mockarty/go-sdk/tester"
)

t := tester.New(tester.WithBaseURL("http://localhost:8080"))
t.HTTP().GET("/me").ExpectStatus(200)
t.Finish()

client := mockarty.NewClient("http://...", mockarty.WithAPIKey("..."), mockarty.WithNamespace("qa"))
_, err := client.ExternalRuns().Report(ctx, "",
    t.ToExternalRun(tester.ExternalRunOptions{
        CaseName:   "me-endpoint",
        AutoCreate: true,
    }),
)
```

`Tester.ToExternalRun(opts)` maps Tester report to
`ExternalRunRequest`: per-step `Protocol/Method/URL/StatusOrCode` go
into `Metadata`, multi-failure errors join with `"; "`, run
duration computed from first/last step timestamps. Same vocabulary
as the Python (`tester.to_report_kwargs`) and Java
(`ExternalRunBridge`) SDKs.

## Examples

The [`examples/`](./examples/) directory has 30+ runnable programs
covering every facet of the SDK. The two most useful starting points
for adopters:

| Example | What it shows |
|---------|---------------|
| [`kitchen_sink/`](./examples/kitchen_sink/) | Full adopter showcase — token-chain → GraphQL → all `Expect*` assertions → `Wrap` grouping → Jira issue create → GitLab pipeline poll → TCM upload. Runs against the testbackend; ~1 s end-to-end. |
| [`multi_protocol/`](./examples/multi_protocol/) | Tester DSL chain across HTTP + GraphQL + SSE + SOAP in one job, zero external infrastructure. Proves the DSL really works over event streams and XML envelopes. |

For protocol-specific examples that need real brokers, see
[`kafka_client/`](./examples/kafka_client/),
[`rabbitmq_client/`](./examples/rabbitmq_client/),
[`grpc_client/`](./examples/grpc_client/) — each ships a
`docker-compose.yml`.

For reporting integration: [`ci_cd_pipeline/`](./examples/ci_cd_pipeline/)
shows JUnit + Allure upload from a CI step;
[`agent_tasks/`](./examples/agent_tasks/) shows how the Tester DSL
emits TCM external runs.

## Test Container

For tests that need a fresh, isolated mock server per package, the
`mockartycontainer` sub-package spawns the `mockarty/cli:latest-mock`
Docker image via testcontainers-go. Drop-in replacement for
`wiremock-testcontainers`. See [SDK Test Container](https://mockarty.ru/docs/sdk-testcontainer)
and the [`examples/testcontainer_mockarty/`](./examples/testcontainer_mockarty/)
example.

## Error Handling

```go
import "errors"

_, err := client.Mocks().Get(ctx, "nonexistent")
if errors.Is(err, mockarty.ErrNotFound) {
    // handle 404
}

var apiErr *mockarty.APIError
if errors.As(err, &apiErr) {
    fmt.Printf("Status: %d, Message: %s\n", apiErr.StatusCode, apiErr.Message)
}
```

## License

The SDK is available under the MIT License. See [LICENSE](LICENSE). Access to
a connected Mockarty server uses that server's terms and workspace permissions.

SDK распространяется по лицензии MIT. См. [LICENSE](LICENSE). При подключении
к серверу Mockarty действуют условия сервера и права доступа в пространстве.
