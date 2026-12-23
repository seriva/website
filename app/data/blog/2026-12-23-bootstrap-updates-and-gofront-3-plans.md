---
title: "Bootstrap Updates and Re-planning GoFront in Go"
date: "2026-12-23"
excerpt: "Bootstrap moved to a unified workflow engine with task-by-task runs and automatic cloud final reviews. With that in place, the GoFront rewrite in Go is back on the roadmap as 3.0."
tags: ["AI", "Workflow", "Go", "GoFront"]
---

In my [last post](/blog/2026-12-14-local-ai-with-pi-and-strata) I set up [Bootstrap](/project/bootstrap) to run [GoFront](/project/gofront) plans locally with Pi and Qwen4 on my homelab. Since then, Pi with Qwen4 has been taking over the main day-to-day development of GoFront, already accounting for 39% of my monthly tokens (2.19B tokens at $0.00) and almost all daily usage over the past couple of weeks.

![Daily processed tokens from Nov 24 to Dec 23 showing Pi at 2.19B tokens (39.0%, $0.00) taking over from Claude Code (1.83B) and Antigravity (1.59B)](/images/daily-tokens-pi-qwen4.png)

Handing the main development loop over to a local model quickly showed where the workflow needed work. These latest updates to Bootstrap are specifically aimed at enabling Pi and Qwen4 to drive real development reliably, and with that in place, I have also re-planned the move of GoFront's compiler itself to Go.

## Recent Changes in Bootstrap

Most of the recent updates are about making long autonomous runs dependable on a local model:

- **One workflow engine (`bs` + `/bs-run`):** The older `/bs-exec` and `/bs-loop` commands are replaced by a single `/bs-run` command (`exec`, `pr`, `local`) backed by a state-machine CLI and JSON workflow files. Projects can also add their own custom flows in `.bootstrap/flows/` without touching Bootstrap itself.
- **Task by task instead of phase PRs:** Plans no longer run whole multi-task phases inside one long session or open a PR per phase. Each task now gets a fresh local write-and-review cycle directly on the plan branch, followed by one full test run and a single PR at the end. Smaller context windows mean fewer mistakes on local models and a cleaner git history.
- **Two-tier model routing and automatic final review:** Model settings, state, and install files now live together under `~/.bootstrap`. You can configure a default tier and an optional high tier in one `models.env` file, including reasoning effort per role. Local Pi + Qwen4 handles the task-by-task work and reviews, and once every task is done, Bootstrap automatically runs one final review over the whole branch with Gemini Neon before opening the PR.
- **Simpler reviews and smoother recovery:** Reviews now sort findings into **Blocking**, **Follow-up**, and **Nit** instead of severity levels, keeping unrelated bugs out of the current diff and in `plans/follow-ups.md`. Interactive prompts also make it easy to hand unfinished work from an interrupted run to a fresh worker or discard it safely.

## Re-planning GoFront in Go (v3.0.0)

Back in November I mentioned rewriting the GoFront compiler in Go for 2.0. Instead, the 2.0 to 2.3 releases focused on making the JavaScript compiler much more faithful to Go, adding typed browser APIs, signals, `//go:embed`, and hardening edge cases. With 2.3 almost wrapped up, the native Go rewrite is back on the roadmap as **GoFront 3.0.0**, and it is going to be built fully with **Pi + Qwen4**, with reviews by **Gemini Neon**.

- **Built for speed, with a stop rule:** The whole reason to move the compiler from JavaScript to a native Go binary is faster builds. The target is at least **3× faster** cold checks and builds. To avoid spending weeks on a rewrite that doesn't pay off, there is an early benchmark gate right after the type checker is ported: if Go isn't hitting that target, I'll pause and rethink before porting the rest.
- **Shaped for Pi + Qwen4:** The rewrite is broken down into 8 stages and 26 small plans with bite-sized tasks, so Pi + Qwen4 can carry the full port task by task while Gemini Neon runs the final review on each completed plan before it merges.
- **Side-by-side testing before switching over:** Both compilers will run together behind the existing test suite so every stage (parsing, type checking, JavaScript output, and WebAssembly output) is verified against the current compiler before the old JavaScript code is retired.
- **Same npm install, native speed:** The finished compiler will ship as a standalone Go binary with the standard library embedded inside it, delivered through npm via platform packages for Linux, macOS, and Windows. From the user side `gofront` will install and work the same way, just noticeably faster.

---

Bootstrap is now set up for local-first development, and GoFront 3.0.0 has a realistic, testable path to a native Go compiler driven by Pi + Qwen4 and reviewed by Gemini Neon. Once the last 2.3 speed and size plan lands, the 3.0.0 port is up next.

You can follow both projects on GitHub: [Bootstrap](https://github.com/seriva/bootstrap) and [GoFront](https://github.com/seriva/gofront).
