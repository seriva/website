---
title: "Running Bootstrap Locally with Pi, Strata, and an RTX A1000"
date: "2026-12-14"
excerpt: "I added the Pi harness back into Bootstrap and set up qwen4-35b-a3b-gsq-rco-iq3_xxs on my homelab's 8 GB RTX A1000 with Strata to run GoFront plans locally."
tags: ["AI", "Homelab", "Workflow", "GoFront"]
---

In my [last post](/blog/2026-12-01-gofront-2-0-and-bootstrap-updates) I wrote about moving [Bootstrap](/project/bootstrap)'s automated workflows onto T3 Code child threads. That setup worked well, but it was tied to cloud providers: Claude Code, Antigravity, and Codex.

I wanted to see how a local model on my homelab server would hold up in the same workflow. To test it, I added the **Pi** coding agent back into Bootstrap and hooked it up to a local Qwen4 model running via [Strata](https://github.com/Niko1221/Strata) on an **NVIDIA RTX A1000**.

## Adding Pi Back to Bootstrap

Bootstrap supported Pi before, so bringing it back was straightforward:

- **Harness and Docker setup:** `install.sh` installs the `bs-*` skills into Pi (`~/.pi/agent/skills/` and `~/.pi/agent/prompts/`), and the Docker agent server now includes `pi` by default next to `claude`, `agy`, and `codex`.
- **T3 Code provider:** Pi now works directly in Bootstrap's role routing and `--pairing` flow. It can run plans, implement phases, or review PRs as a T3 Code child thread, with `strata/qwen4-35b-a3b-gsq-rco-iq3_xxs` as its default model.

Because it plugs into the same pipeline, the local model runs the exact same TDD loop, probes, reviews, and quality gates as the cloud models.

## Running Qwen4 35B on an 8 GB RTX A1000 with Strata

My homelab server only has an **NVIDIA RTX A1000** (8 GB VRAM), which I originally put in for video encoding. Normally a 35B model with a large context window wouldn't fit on an 8 GB card, or it would crawl on CPU offload.

Two things make `qwen4-35b-a3b-gsq-rco-iq3_xxs` work well here:

- **MoE and 3-bit quantization:** Qwen4-35B-A3B has 35B total parameters, but only about 3B are active per token. With `iq3_xxs` quantization on top, each token takes very little compute.
- **Expert caching in Strata:** Instead of trying to load the full model into VRAM, Strata uses the GPU as a cache. Attention layers, the KV cache, and the most active experts sit in VRAM (around 7.4 GB out of 8 GB, holding about 2,600 experts), while the rest stay in system RAM and stream over PCIe when needed.

![Strata Monitor showing qwen4-35b-a3b-gsq-rco-iq3_xxs running on an NVIDIA RTX A1000](/images/strata-monitor-qwen4-a1000.jpg)

After more than a thousand requests during real agent runs, the numbers on the Strata Monitor look solid for an 8 GB card:

- **~47 tokens/s average decode** (recent turns at 47 to 54 t/s, peaking around 65 t/s) and **~676 t/s average prefill**, with requests averaging **~76k input tokens** out of a **256k context window**.
- **85 to 91% VRAM hit rate** for experts, around **28 GB of system RAM** used, and **0 MB/s disk read** over PCIe Gen3 x8.
- **97% prompt cache reuse** across consecutive turns, so short tool calls finish in a few seconds.

## Tuning for Long Runs

Autonomous plans can keep both the GPU and CPU busy for hours, and this server only has a 135W PSU. To keep temperatures and power draw stable during long sessions, I added a small `systemd` unit (`/etc/systemd/system/power-limits.service`) that caps the A1000 at 40W with clocks locked to 210 to 1050 MHz, and limits the CPU to 25W through Intel RAPL:

```
[Unit]
Description=Cap GPU power/clocks and CPU RAPL limits for 135W PSU stability
After=nvidia-persistenced.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/bin/nvidia-smi -pm 1
ExecStart=/usr/bin/nvidia-smi -pl 40
ExecStart=/usr/bin/nvidia-smi --lock-gpu-clocks=210,1050
ExecStart=-/bin/sh -c 'echo 25000000 > /sys/class/powercap/intel-rapl:0/constraint_0_power_limit_uw'
ExecStart=-/bin/sh -c 'echo 25000000 > /sys/class/powercap/intel-rapl:0/constraint_1_power_limit_uw'

[Install]
WantedBy=multi-user.target
```

## Running GoFront Plans

Speed is nice, but what matters is whether the model can actually write working code. I have been pointing Pi and Strata at [GoFront](/project/gofront) plans to see how it handles real compiler work: writing failing tests first, probing edge cases, passing lint and tests, and opening clean phase PRs.

Once a plan finishes running locally, I review the final PR with **Gemini 4 Neon** and **Claude Opus 5.5** to catch anything it missed. So far, the results have been surprisingly good.

---

Getting ~47 to 54 tok/s from a 35B model at 70k+ context on an 8 GB A1000 is better than I expected, and letting the homelab execute plans before a final Neon and Opus 5.5 review is working well.
