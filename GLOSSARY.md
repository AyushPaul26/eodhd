# eodhd contribution process

How changes from outside contributors, many of them AI agents, are checked and accepted into this Go wrapper for the EODHD API.

## Language

**Definition of done**:
The one list of conditions every pull request must meet before it can merge. It is written once in `AGENTS.md`, and it is the standard that maintainer reviews check against.
_Avoid_: PR checklist, quality gates, acceptance rules

**Maintainer review**:
A review of one pull request that the maintainer starts by hand and that runs in a Claude cloud session. It checks the pull request against the definition of done and posts comments only. It never approves and never pushes.
_Avoid_: auto-review, bot review, AI review

**Outside contributor**:
Anyone without write access who opens a pull request from a fork. A human or an AI agent.
_Avoid_: external dev, third party
