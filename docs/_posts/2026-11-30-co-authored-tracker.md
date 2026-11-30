---
layout: single
title: "Co-authored tracker"
date: 2026-11-30
categories: [meta]
---

I have extensively used Copilot while developing Duh's MOD tracker. My idea was to enforce the code quality I expect rather than trying to teach LLMs how to code. I also wanted to leverage the exploratory nature of LLM-generated solutions while minimizing token-window clutter.

This is why I opted for a planning loop built on top of worker components: coding and unit testing on one side, driven by tasks from the planning loop, and anti-regression and validation against the reference on the other. There is actually a feedback loop here as well, since validation can unblock new coding tasks according to the planning loop.

Coding itself does not heavily depend on preserving context in the token window. Instead, it loads what it needs from an activity-trace artifact, which is updated as soon as unit tests pass for a small coding task. The coding process is test-driven in its own branch, which is sufficient to absorb most of the verbosity of LLM-generated code while keeping the main branch neat code-wise.

The task is also simplified by the availability of a reference implementation, but that alone does not explain the level of quality achieved in the tracker. Implementing feature-locked rendering is also key to achieving the result quality, and this aspect alone warrants further investigation.

Anyway, the tracker supports MOD (ProTracker), S3M (Scream Tracker 3), IT (Impulse Tracker), and MPTM (OpenMPT), with various combinations of features and capabilities.

Unsupported configurations or features in these files are flagged and, in most cases, prevent the file from being rendered. This is key to efficient code generation: think of it as boundary checking that constrains the problem space. Feature support is already good and will gradually expand over time.

PS. This week, many other practitioners are explaining the same ideas under what has been coined/marketed as "harnessing" or "software factory."

PS2. Since the generated code is small, I repeatedly curate it. I still know extensively how it works. In a larger project I would not and it will be ok for various reasons I'll develop in a coming post.
