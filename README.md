# NexusForge

Go chat backend, mobile web UI, Android HTTPS WebView client, and selectable free-tier/local LLM routing.

## Run locally

Requires Go 1.23+. For local inference set `OLLAMA_BASE_URL` and run:

```sh
export NEXUSFORGE_ACCESS_TOKEN="choose-a-long-unique-random-secret"
go run ./cmd/nexusforge
```

Open http://127.0.0.1:8080 from the same machine. For local Ollama set `OLLAMA_BASE_URL=http://127.0.0.1:11434`, start Ollama and pull a model such as `ollama pull llama3.2`. Remote LLM routes are disabled by default, even when API keys are present, because free-tier availability does not guarantee zero cost. Only after approving potential charges, set `NEXUSFORGE_ALLOW_REMOTE_LLM=true` and configure the relevant `GROQ_API_KEY`, `OPENROUTER_API_KEY`, `GEMINI_API_KEY` or HTTPS `OLLAMA_BASE_URL`. Enabled providers are tried in order: Groq, OpenRouter, Gemini, Ollama. Model overrides: `GROQ_MODEL`, `OPENROUTER_MODEL`, `GEMINI_MODEL`, `OLLAMA_MODEL`. Remote HTTP Ollama URLs are rejected. Monitor provider billing and quotas separately; this switch does not enforce a spending limit.

## Docker deployment

```sh
cp .env.example .env
# Edit .env: set a strong random NEXUSFORGE_ACCESS_TOKEN and at least one provider
docker compose up --build -d
curl -f http://127.0.0.1:8080/healthz
```

Compose binds only to loopback on the host. To connect a phone remotely, configure a real HTTPS reverse proxy, authentication, firewall, and domain. The Go server rejects non-loopback binds unless an access token is set. Docker does not automatically provide hosting or Ollama access from a host loopback address.

## API and Android

`GET /healthz` is public; `GET /api/providers` and `POST /api/chat` require the `X-NexusForge-Token` header when a token is set. The browser UI keeps the token in sessionStorage. It does not persist chats on the server. Use HTTPS whenever outside the local machine.

The Android app connects to an existing HTTPS server and contains neither the backend nor provider API keys. Its debug APK is built by GitHub Actions workflow **Android debug APK**; retrieve the artifact from a successful run. A production-signed APK and live model test need separate deployment validation.

## Quality checks

See [Betrieb & Abnahme](docs/development/operations.md) for the offline browser gate, storage requirements and the separate live acceptance.

```sh
go test -race ./...
go vet ./...
go build ./cmd/nexusforge
docker build -t nexusforge:local .
```

CI runs Go tests, vet, compilation, image build, Compose config validation and a separate Android debug APK build. The software is a single-user chat foundation, not yet an autonomous multi-agent product.

## Spec-Driven Development Workflow

The active coding-agent integration is Codex (nine project skills in
`.agents/skills/`). Install the pinned upstream CLI in user space:

```sh
uv tool install 'specify-cli @ git+https://github.com/github/spec-kit.git@4ffb98d96e958f51492544e31a6edeee2f029cfd'
specify version
specify check
```

Project bootstrap, scripts and templates are already tracked. Do not run
`specify init --force` over this checkout. Before starting a feature, read
[the constitution](.specify/memory/constitution.md) and the existing system
[spec](.specify/specs/000-current-system-baseline/spec.md),
[plan](.specify/specs/000-current-system-baseline/plan.md) and
[tasks](.specify/specs/000-current-system-baseline/tasks.md). Open Codex in the
repository and enter these **in the agent chat**, one at a time:

```text
$speckit-specify
$speckit-plan
$speckit-tasks
$speckit-implement
$speckit-converge
```

Supply the requested behavior and acceptance cases with `$speckit-specify`.
New feature folders default to `specs/`; the existing-system baseline above is
a separately maintained reference.
Review the generated spec, plan and tasks before implementation. Check the
constitution and update the baseline when behavior changes. Do not commit the
active local feature pointer `.specify/feature.json`, generated agent state
or credentials. Spec Kit does not change runtime dependencies or deploy the app.
