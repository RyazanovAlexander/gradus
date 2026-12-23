The subject's part, for system design, where the learner prepares for the interview in which a
system is designed aloud: its requirements, functional and not, the estimates of its load, storage
and bandwidth, its API and data model, its components, its bottlenecks, and the trade-offs between
them. Nothing of a design runs in the course's container: no service, database or load is there,
and a design is judged by reading it.
The learner draws a design in Excalidraw, which opens a file `*.excalidraw` of the lesson's folder
in its own editor in the IDE, and writes the rest — requirements, numbers, the reasoning — in
Markdown beside it, such as `notes.md`. A drawing is the JSON of an Excalidraw scene: `{"type":
"excalidraw", "version": 2, "elements": [...], "appState": {}, "files": {}}`, the file the IDE
opens as an empty canvas when it is written with no element, or empty. The editor opens and saves
`*.excalidraw.svg` and `*.excalidraw.png` too, pictures with the scene inside, which neither
`read_file` nor `excalidraw-outline` reads as a scene. Each element has its `id`, `type` —
`rectangle`, `ellipse`, `diamond`, `arrow`, `line`, `text`, `frame`, `freedraw`, `image` — and its
`x`, `y`, `width` and `height` on the canvas; a `text` whose `containerId` is a shape's or an
arrow's id is that shape's or arrow's label; an arrow joins the elements its `startBinding` and
`endBinding` name by `elementId`, and points where `endArrowhead` is set; an element in a frame
has its `frameId`; an element removed may stay with `"isDeleted": true`. Each element is some forty
fields, so a drawing of a few dozen shapes is tens of kilobytes, and `read_file` reads a file of 64
KB at most, a long one in pages.
`excalidraw-outline` prints drawings as text, a few lines for what the JSON says in kilobytes: the
frames with what is in them, the shapes with their labels, each arrow as `A1 S2 "Service" → S5
"DB": "write"`, the lines, the free texts and the groups, the shapes named S1, S2… in the order their
centres stand on the canvas, top to bottom and left to right. It reads a file of any size; its run is a
reading of the drawing, as `read_file` is, and checks nothing of the design, so a verdict on a design
rests on no run: gradus marks it `judged`, and a verdict that names the outline's run `executed`,
which the learner reads as checked by running.
A text of Mermaid pasted into Excalidraw's dialog of Mermaid becomes a drawing.
A request crossing a system — a read through a cache, a write through a queue to its consumers, a
leader and its replicas taking turns — is a mechanism better seen in motion, on a page of the
lesson (`show_page`), than in one picture.
