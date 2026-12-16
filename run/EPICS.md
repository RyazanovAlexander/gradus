# EPICS.md — epics for later of gradus

The epics that are not taken yet ([RUN.md](../RUN.md), "Epics").

- A row has a result and a basis, no tasks yet. The order of the rows is the
  order the epics are taken in, until the owner decides otherwise.
- Read when the next epic is chosen and planned, not by each task. Once an
  epic is split into tasks, they go to `RUN.md` and its row leaves.
- Numbers are not reused: next — E12.

## Epics for later

| ID | Epic | Result | Basis |
|---|---|---|---|
| E11 | The learner's own kits | The learner adds kits of their own beside those built into the binary. How is decided first, in the planning of the epic, but one way is required: the learner describes in a dialog with the model what they want to learn, and the model writes the kit for them at their request — `kit.yaml`, its picture, its prompt, its commands, its image and the description of its environment. A learner's kit lies on their machine, outside the binary, and gradus reads it by the same contract as the kits built in. | DECISIONS.md, entry 41 ("Deferred by the owner": where a learner's kit lies, what gradus trusts in a kit it did not ship, how a kit is checked before it is built); entries 8, 27, 35, 36. |
