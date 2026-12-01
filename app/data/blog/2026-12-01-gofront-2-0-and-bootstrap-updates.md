---
title: "GoFront 2.0 and Bootstrap Updates"
date: "2026-12-01"
excerpt: "GoFront 2.0.0 is out with real Go type checking, typed browser APIs, signals, and go:embed. Along the way, Bootstrap got cleaner skills, smarter model pairing, and faster loops."
tags: ["Go", "GoFront", "AI", "Workflow", "Release"]
---

A few weeks ago I wrote about letting [Bootstrap](/project/bootstrap) run plans end-to-end while I focused on planning and steering ([Full Agentic Automation with Bootstrap](/blog/2026-11-07-bootstrap-loop-and-gofront-1-9)). Since then, [GoFront](/project/gofront) 2.0.0 shipped — and building it pushed Bootstrap through a lot of practical improvements too.

## GoFront 2.0.0

The theme of 2.0.0 is simple: **writing frontend code in GoFront should feel like writing real Go.**

- **Stricter Go checks and clearer errors:** Code that standard Go rejects is now a compile error instead of something that quietly misbehaves in the browser. Error messages also point straight at the offending expression and use Go's own wording.
- **Typed browser APIs:** Browser globals (`document`, `window`, `fetch`) and packages like `gofront/dom`, `gofront/canvas`, and `gofront/webgpu` are now typed. A typo in a DOM method or a missing element assertion gets caught before you even open a browser, with zero extra JavaScript in the output.
- **Signals for `.templ`:** `gom` now has reactive signals (`NewSignal`, `NewComputed`, `Effect`). When a signal changes, only the bound text or attribute updates in place — no full re-render needed.
- **`//go:embed`:** Standard Go file embedding now works on both JavaScript and WebAssembly, so templates, shaders, or data files can ship right inside the build with no extra network request.
- **Faster dev loop and smaller bundles:** `gofront dev` now only re-checks the packages affected by an edit (and watches embedded files too), and unused code is dropped from the final JavaScript bundle.

This website is already running on GoFront 2.0.0 — its navbar, modals, contact form, and search navigation are now driven by `gom` signals, and all browser calls are type-checked.

## What Changed in Bootstrap

Using Bootstrap heavily for a release this size exposed plenty of rough edges. The nice part is that Bootstrap improves through its own agentic feedback loop: after a run finishes, I have an agent look back at what actually happened — where workers stalled, repeated work, or tripped over a rule — turn that into a small fix in Bootstrap, and redeploy it before the next run.

Over a few rounds of that, the workflow got noticeably calmer, faster, and harder to trip up:

- **Cleaner command names and ad-hoc skills:** `/design-plan`, `/execute-plan`, and `/dev-loop` are now `/bs-plan`, `/bs-exec`, and `/bs-loop`. I also added `/bs-task`, `/bs-review`, and `/bs-probe` for smaller day-to-day fixes and investigations that don't need a multi-phase plan.
- **Better model pairing and escalation:** Automated workflows now run through T3 Code child threads, so each role gets an explicit model and reasoning effort. One model can write the code, another can review it, and a stronger model can step in if a fix round gets stuck.
- **Less noise, fewer wasted runs:** Mechanical steps (git checks, commits, CI waits, review state) now run through small tested helper scripts, and workers get short role-specific briefs instead of giant prompt files. Phases avoid redundant test runs, and docs-only tweaks skip the full test suite.
- **Safer reviews and git hygiene:** PR workflows refuse to touch uncommitted work, save their review state on the PR so resumes are reliable, and automatically log unrelated pre-existing bugs as follow-ups instead of derailing the current phase.

---

Both projects are in a much better place now: GoFront catches mistakes early and stays out of the way, and Bootstrap handles the repetitive grind with fewer surprises.

You can check out the [GoFront 2.0.0 changelog](https://github.com/seriva/gofront/blob/main/CHANGELOG.md) and [Bootstrap](https://github.com/seriva/bootstrap) on GitHub. Let me know what you think.
