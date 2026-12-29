# Legnaris

<p align="center"><img src="docs/assets/banner.png" alt="Legnaris, a project by Paulo Valleriote: a 5E character sheet that does the math, so you can play. Go, MongoDB, RabbitMQ, React, TypeScript, PWA." width="100%"></p>

[![Images](https://img.shields.io/github/actions/workflow/status/paulo-valleriote/legnaris/ci-images.yml?branch=main&style=flat-square&label=images&labelColor=1B2632)](https://github.com/paulo-valleriote/legnaris/actions/workflows/ci-images.yml)
![Go 1.26](https://img.shields.io/badge/language-Go_1.26-00ADD8?style=flat-square&labelColor=1B2632)
![MongoDB](https://img.shields.io/badge/database-MongoDB-47A248?style=flat-square&labelColor=1B2632)
![React](https://img.shields.io/badge/ui-React-087EA4?style=flat-square&labelColor=1B2632)
[![MIT license](https://img.shields.io/badge/license-MIT-8A6A3F?style=flat-square&labelColor=1B2632)](LICENSE)

**A living 5E character sheet for players at the table.** Change one value and the rest follows: you read, roll and update your character mid-play without doing arithmetic.

**Live demo:** [legnaris.paulovalleriote.io/demo](https://legnaris.paulovalleriote.io/demo), no account required.

<p align="center"><img src="docs/assets/hld.png" alt="High-level design: the player uses an installable React web app that talks to a Go API. The API stores sheets and pending work in MongoDB. A relay and a worker pick up that work through RabbitMQ, send sign-up codes with Resend and send generation prompts to OpenRouter. The services run with Docker Compose on one VPS." width="100%"></p>

<p align="center"><sub>A simplified view. The decisions behind it are in <a href="#architecture">Architecture</a>.</sub></p>

![The public demo sheet of an invented level 3 Cleric, with armor class, hit points, death saves, conditions and roll modes](docs/assets/demo.png)

## Why

Players at the table should not do arithmetic: change one value and the rest of the sheet follows.

## Features

- **Derived values:** modifiers and totals recalculate through a dependency graph, with a preview before you save.
- **Dice:** tap a modifier to roll it, with normal, advantage or disadvantage.
- **Drafts:** unsaved edits are kept on your device, so a crash does not cost the evening.
- **Campaigns:** players join by invite code, the Game Master reads their sheets, and the table has a text chat.
- **AI generation:** on the hosted Paid plan (USD 6.79 a month), a prompt produces a draft character, NPC or enemy that you review before accepting.
- **Installable:** a web app made for a phone in one hand, which also works on desktop.

## Getting started

You need Docker (for MongoDB and RabbitMQ), Go 1.26.12, Node.js 24 and `make`. Running it locally is free and needs no `.env`.

```bash
git clone https://github.com/paulo-valleriote/legnaris.git
cd legnaris
make dev
```

This starts a clean database and broker, the API on port 8080 and the web app on <http://localhost:5173>. Nothing survives between runs. Use Chrome, Edge or Firefox: Safari rejects the session cookies on `http://localhost`.

Port changes, running each piece on its own and troubleshooting are in [docs/development.md](docs/development.md).

## Usage

1. Open <http://localhost:5173> and register.
2. Copy the 6-digit code from the `[worker]` lines in the terminal. Development sends no email.
3. Create a 5E character sheet.
4. Change a value, preview what it affects and save. `Ctrl+S` saves too.
5. Tap a modifier to roll it.

## Architecture

| Concern | How | Why |
| --- | --- | --- |
| Rules | Code-defined templates (typed fields, declarative formulas) compiled into a dependency graph. [Sheets](context/sheets.md) | One reviewed engine serves different sheets. The cost: users cannot create templates, and a new system needs a release. |
| Processes | API, relay and worker are separate processes built from one Go module. [Architecture](context/architecture.md) | A broker, email or LLM outage must not reach HTTP. The cost: more deployments to run. |
| Consistency | MongoDB transactions on a single-member replica set | Flows that write several documents stay atomic. The cost: a replica set in every environment, with no failover. |
| Concurrent saves | A save is a compare-and-swap on the sheet version, and the client retries a conflict | A stale tab cannot silently overwrite a newer sheet. |
| Email | Outbox in the database, published to RabbitMQ with confirms. [Events and email](context/events-and-email.md) | A request is not lost if the broker is down. Delivery is at least once, so a message can repeat. |

## Limitations

Legnaris is live and in development.

- Only 5E, through SRD 5.2.1. There are no user-made templates.
- The interface is English only.
- Opening and saving a sheet need the network. There is no offline editing.
- A sheet exports as a JSON file and imports back through the Sheets page (up to 1 MiB and one plan slot).
- The campaign chat is the only real-time feature. The Game Master's view of a sheet can be a minute behind.
- Production is one server and one database member: no failover, and backups are manual.
- The load-test target for saves (100 requests per second, p95 under 200 ms) has no recorded passing run.

## Development

| Command | What it does |
| --- | --- |
| `make test` | Go tests. Integration tests skip themselves without MongoDB |
| `make test-race` | The same with the race detector |
| `make vet` and `make lint` | Go static checks (`lint` needs golangci-lint) |
| `make bench-dag` | Recalculation benchmark |
| `make test-web` | Web unit and rendering tests (run `npm ci` in `web/` first) |
| `make lint-web` | Prettier, ESLint and type-check |

Browser tests, CI jobs, load testing and API captures are in [docs/development.md](docs/development.md).

## Links

- [Development guide](docs/development.md)
- [Context map](context.md): the purpose, decisions and limits of each area
- [Glossary](GLOSSARY.md) and [design system](DESIGN.md)
- [Production deploy](deploy/README.md)

## License

The code is under the [MIT license](LICENSE). The 5E templates include material from SRD 5.2.1 under CC-BY-4.0, attributed on the app's [SRD page](https://legnaris.paulovalleriote.io/srd).

Built by Paulo Valleriote · [GitHub](https://github.com/paulo-valleriote) · [LinkedIn](https://www.linkedin.com/in/paulovalleriote)
