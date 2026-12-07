# LLD Guides

Reference material for LLD interview prep. Each file covers one specific topic.
Read in the order below depending on what you're revising.

---

## Reading Order

### Before a practice session (full refresh — ~20 min)

| # | File | What You Get |
|---|---|---|
| 1 | `HOW-TO-APPROACH-LLD.md` | The end-to-end process — phases, time budget, code order |
| 2 | `MARKDOWN-FILES-GUIDE.md` | What to write before coding and why |
| 3 | `ENTITY-IDENTIFICATION.md` | How to pick entities and cut the ones you don't need |
| 4 | `SOLID-CHECKLIST.md` | Design principles with Go examples |
| 5 | `GO-ARCHITECTURE.md` | Go-specific patterns — receivers, mutex, interfaces, errors |
| 6 | `LOCKING-GUIDE.md` | The three locking patterns and when to use each |
| 7 | `INTERVIEW_GUIDE.md` | Fail signals, scoring tiers, what the interviewer is actually checking |

---

### Quick refresh before a specific topic

| I'm struggling with... | Read |
|---|---|
| Running out of time / doing too much | `HOW-TO-APPROACH-LLD.md` |
| Too many entities / over-engineering | `ENTITY-IDENTIFICATION.md` |
| Concurrency bugs / mutex mistakes | `LOCKING-GUIDE.md` |
| Writing Java-style code in Go | `GO-ARCHITECTURE.md` |
| Design principles (SRP, OCP, etc.) | `SOLID-CHECKLIST.md` |
| What the interviewer actually scores | `INTERVIEW_GUIDE.md` |

---

### For the AI reviewer

| File | Purpose |
|---|---|
| `AI-JUDGE-GUIDE.md` | Scoring rubric, bug checklist, recurring patterns, challenge questions |

This file is not for revision — it's instructions for any AI agent reviewing your code.

---

## File Map

```
guides/
  HOW-TO-APPROACH-LLD.md     — process + time budget + self-review checklist
  MARKDOWN-FILES-GUIDE.md    — NOTES.md template, what not to write
  ENTITY-IDENTIFICATION.md   — 3-step filter, entity vs value object, relationships
  SOLID-CHECKLIST.md         — SRP, OCP, LSP, ISP, DIP with Go examples
  GO-ARCHITECTURE.md         — receivers, RWMutex, interfaces, errors, constructors
  LOCKING-GUIDE.md           — 3 locking patterns, decision table, defer rule
  INTERVIEW_GUIDE.md         — clarifying questions, fail signals, scoring tiers
  AI-JUDGE-GUIDE.md          — rubric, bug checklist, recurring mistakes (problems 11–14)
```
