# Markdown Files Guide

## The Rule

**Write exactly one file before coding: `NOTES.md`**

It has five sections, written in 5 minutes max:

```markdown
## Functional Requirements
- (copy from problem statement)

## Phase 1 — Clarifications
- (3–5 questions you'd ask)

## Phase 2 — Entities
- CoreEntity(fields)
- ManagerStruct(map[id]*Entity)
- ValueObject(fields)
- EnumType

## Phase 3 — Relationships
- A --has-many--> B
- System --uses--> StrategyInterface

## Phase 4 — Core Data Structures
- map[id]*Entity for O(1) lookup

## Phase 5 — Public API
- Method(params) (ReturnType, error)
```

That's it. After this, code.

---

## What Not to Do

Don't create separate files for requirements, entities, flows, and relationships. That is 60+ minutes of writing before a single line of code exists. In a real interview, the interviewer sees none of it.

The value of `NOTES.md` is forcing you to think, not producing documentation.
