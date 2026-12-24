# EPICS.md — epics for later of gradus

The epics that are not taken yet ([RUN.md](../RUN.md), "Epics").

- A row has a result and a basis, no tasks yet. The order of the rows is the
  order the epics are taken in, until the owner decides otherwise.
- Read when the next epic is chosen and planned, not by each task. Once an
  epic is split into tasks, they go to `RUN.md` and its row leaves.
- Numbers are not reused: next — E19.

## Epics for later

| ID | Epic | Result | Basis |
|---|---|---|---|
| E15 | The client for the iPad | gradus is installed on the iPad with an icon of its own and opens full screen. While the computer does not answer it says to start gradus there, and connects by itself once it does; after sleep or a lost network it comes back to the same lesson. The lesson fits the tablet: the panel and the IDE's tree of files hidden at first, room for code above the keyboard on the screen, targets a finger hits. First task, before any code: an hour of a lesson on a real iPad with a keyboard; if code is not comfortable to write there, the epic stops and the owner decides. | E14, and an iPad, which the owner has not yet. Entries 17, 24, 25 and 26. The owner, 2026-12-24: a web app added to the Home Screen, one for every client; no app of the App Store. To check first: whether the installed app keeps the pairing made in Safari. The probe of 2026-12-24 in WebKit with the iPad's sizes: 52 columns of code beside the panel, 102 without it, 11 lines above a keyboard on the screen. |
| E16 | gradus installed on Linux and macOS | A release for amd64 and arm64 that the learner installs without Go or Node, starts by one action and may have started at sign-in; the first screen checks Docker and the engine and says what is missing. On macOS a whole lesson passes with Docker Desktop, the files of `workspace/` the learner's own. Docker stays required. | Entries 9, 27 (the vendors' terms, read again before gradus is given to others), 30, 35 and 44. Needs a Mac for the probe and the signing. The code compiles for macOS already; the kit of Rattle has no arm64. |
| E17 | gradus installed on Windows | The learner installs and starts gradus on Windows, and a whole lesson passes, its IDE and `go test -race` among it. Docker stays required. | E16. Entries 30, 35, 44 and 45. By default the Linux build inside WSL 2: a native one has no uid for the image, no lock of a folder and no groups of processes. Needs a computer with Windows. |
| E18 | Other tablets and computers as clients | The client of the iPad installed on an Android tablet and, from Chrome, Edge or Safari, on another computer with Windows, macOS or Linux, each checked by a whole lesson; what differs from the iPad is mended. | E14 and E15. |
