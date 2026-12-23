---
title: "Bootstrap Updates and Re-planning GoFront in Go"
date: "2026-12-23"
excerpt: "Bootstrap moved to a unified workflow engine with task-by-task runs and automatic cloud final reviews. With that in place, the GoFront rewrite in Go is back on the roadmap as 3.0."
tags: ["AI", "Workflow", "Go", "GoFront"]
---

In my [last post](/blog/2026-12-14-local-ai-with-pi-and-strata) I set up [Bootstrap](/project/bootstrap) to run [GoFront](/project/gofront) plans locally with Pi and Qwen4 on my homelab. Running larger plans that way quickly showed where the workflow could be smoother. Now that Bootstrap is in better shape, I have also re-planned the move of GoFront's compiler itself to Go.

## Recent Changes in Bootstrap

Most of the recent updates are about keeping long autonomous runs reliable, especially on a local model:

- **One workflow engine (`bs` + `/bs-run`):** The older `/bs-exec` and `/bs-loop` commands are replaced by a single `/bs-run` command (`exec`, `pr`, `local`) backed by a state-machine CLI and JSON workflow files. Projects can also add their own custom flows in `.bootstrap/flows/` without touching Bootstrap itself.
- **Task by task instead of phase PRs:** Plans no longer run whole multi-task phases inside one long session or open a PR per phase. Each task now gets a fresh local write-and-review cycle directly on the plan branch, followed by one full test run and a single PR at the end. Smaller context windows mean fewer mistakes on local models and a cleaner git history.
- **Two-tier model routing and automatic final review:** Model settings, state, and install files now live together under `~/.bootstrap`. You can configure a default tier and an optional high tier in one `models.env` file, including reasoning effort per role. Local Qwen4 handles the task-by-task work and reviews, and once every task is done, Bootstrap automatically runs one final review over the whole branch with a stronger cloud model before opening the PR.
- **Simpler reviews and smoother recovery:** Reviews now sort findings into **Blocking**, **Follow-up**, and **Nit** instead of severity levels, keeping unrelated bugs out of the current diff and in `plans/follow-ups.md`. Interactive prompts also make it easy to hand unfinished work from an interrupted run to a fresh worker or discard it safely.

## Re-planning GoFront in Go (v3.0)

Back in November I mentioned rewriting the GoFront compiler in Go for 2.0. Instead, the 2.0 to 2.3 releases focused on making the JavaScript compiler much more faithful to Go, adding typed browser APIs, signals, `//go:embed`, and hardening edge cases. With 2.3 almost wrapped up, the native Go rewrite is back on the roadmap as **GoFront 3.0**, this time planned around what I learned running local agents.

- **Built for speed, with a stop rule:** The whole reason to move the compiler from JavaScript to a native Go binary is faster builds. The target is at least **3× faster** cold checks and builds. To avoid spending weeks on a rewrite that doesn't pay off, there is an early benchmark gate right after the type checker is ported: if Go isn't hitting that target, I'll pause and rethink before porting the rest.
- **Shaped for local models:** The rewrite is broken down into 8 stages and 26 small plans with bite-sized tasks, so local Qwen4 can handle most of the steady porting work while cloud models take the trickier architectural steps and final reviews.
- **Side-by-side testing before switching over:** Both compilers will run together behind the existing test suite so every stage (parsing, type checking, JavaScript output, and WebAssembly output) is verified against the current compiler before the old JavaScript code is retired.
- **Same npm install, native speed:** The finished compiler will ship as a standalone Go binary with the standard library embedded inside it, delivered through npm via platform packages for Linux, macOS, and Windows. From the user side `gofront` will install and work the same way, just noticeably faster.

---

Bootstrap now fits local-first runs much better, and GoFront 3.0 has a realistic, testable path to a native Go compiler. Once the last 2.3 speed and size plan lands, the 3.0 port is up next.

You can follow both projects on GitHub: [Bootstrap](https://github.com/seriva/bootstrap) and [GoFront](https://github.com/seriva/gofront).
