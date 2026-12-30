# SneakVault UI Kit — Phase 1

## Sources of truth

| Layer | Source | Role in this repo |
| --- | --- | --- |
| **AntiSlopUI** | https://github.com/Vanszs/AntiSlopUI | Design *rules*: anti-generic hierarchy, expressive type, brand-first hero, no purple/Inter clichés, light motion |
| **shadcn/ui** | `components.json` + `src/components/ui/*` | Accessible primitives (`button`, `input`, `label`, `badge`) installed via official CLI |
| **Origin UI** | https://originui.com (built on shadcn) | Pattern library for later ecommerce pieces (size picker, cart drawer, checkout stepper) — copy into `components/ui` as needed |

## Brand tokens (AntiSlopUI-aligned)

Defined in `src/app/globals.css`:

- Display type: **Fraunces** (`--font-display`)
- Body type: **Outfit** (`--font-body`)
- Ink / surface / acid accent: `--sv-ink`, `--sv-surface`, `--sv-accent`
- shadcn CSS variables (`--primary`, `--accent`, `--ring`, …) map onto those tokens so registry components stay on-brand

## Adding more UI

```bash
cd frontend
npx shadcn@latest add <component> -y
```

For Origin UI blocks: paste into `src/components/ui/` (or a feature folder), keep imports via `@/lib/utils` / `@/components/ui/*`, and re-check AntiSlopUI (contrast, type hierarchy, no decorative clutter).
