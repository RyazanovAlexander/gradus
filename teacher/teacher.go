// Package teacher is gradus's teacher (DECISIONS.md, entry 9): a folder with a prompt, embedded into
// the binary. Its prompt is the system prompt of a course's chat (entry 29), and once the course's
// goal is confirmed its part for the route and the lesson follows it (entry 32), and the subject's
// part after that. The first two are the same for every subject: before the goal no kit is chosen,
// and a subject's own prompt — its practices, how it is verified — comes with the kit; until there
// is more than one kit, the subject is Go. What the model may run is its list, teacher.yaml
// (entries 14 and 35): Commands. The kit's description, for the page of kits, is kit.yaml (entry
// 36): Kits.
package teacher

import _ "embed"

// Prompt is the teacher's prompt: who the tutor is, where the course stands, and what the chat's
// tools are for. How to teach is the model's (entry 3).
//
//go:embed prompt.md
var Prompt string

// Route is the teacher's part for the route and the lesson, added to the system prompt once the
// course's goal is confirmed: what the route and a lesson are, and the tools that change the one
// and open and write the other. What to put in them is the model's.
//
//go:embed route.md
var Route string

// Go is the subject's part, added after Route: what a task of Go is made of in the course's
// container, and how code that runs goroutines is checked by running it (entries 6, 9 and 32). What
// to teach is the model's.
//
//go:embed go.md
var Go string
