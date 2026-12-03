# Agent instructions — Digital Card Companion

Read `docs/PRD.md` in full before planning or changing code. Treat its business rules, scope, FR acceptance criteria and privacy constraints as product source of truth. Proposed implementation defaults can be refined, but document deviations and ask before changing product behavior.

## Workflow
1. Inspect repository and existing conventions; do not overwrite unrelated work.
2. First provide implementation plan, architecture and milestone breakdown mapped to FR IDs; identify contradictions/risks and explicitly state assumptions. Do not code on the initial planning-only request.
3. Implement incrementally when asked, beginning with deterministic testable game engine, then room/WS, UI, hardening. Keep README and contract docs current.
4. Run relevant tests/build/lint and report exact results, failures and remaining gaps. Never claim manual multiplayer playtest unless actually performed.

## Constraints
- Mobile-first, smartphone only, co-located physical interaction. No accounts, database, matchmaking, chat, bots, spectator or additional shared screen in MVP.
- Prefer React/TypeScript/Vite/Tailwind and Go/Gin/WebSocket; one backend process, in-memory state, simple Docker setup. Avoid unnecessary dependencies and abstractions.
- Server authoritative; serialize all room mutations, including timers and disconnects. Validate ownership/minimum, phases, permissions and action dedup. Private hands must never leak to other clients, including host. Use separate outbound DTOs, not raw internal state.
- No turn, visible gameplay timer, automatic timing hints, or digital star voting. Host confirms physical consensus; player may request refocus. Never change the original card rules to make implementation easier.
- Write engine tests for error priority, rewards, caps, stars, concurrency and reconnect; use controlled deck only in tests. Run `go test -race ./...` and frontend tests. Add multi-client integration/E2E and document local LAN access.
- Do not copy original artwork/logos, add external analytics, access production credentials or deploy without explicit instruction. Keep secrets and private cards out of logs.
- Use clear conventional names and concise comments; document assumptions, API/event contract and deviations in repo. Keep scope bounded.
