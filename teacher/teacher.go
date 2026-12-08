// Package teacher is gradus's teacher (DECISIONS.md, entry 9): a folder with a prompt, embedded into
// the binary. Its prompt is the system prompt of a course's chat (entry 29), and once the course's
// goal is confirmed its part for the route and the lesson follows it (entry 32). It is the same for
// every subject: before the goal no kit is chosen, and a subject's own prompt — its practices, how
// it is verified — comes with the kit. What the model may run is its list, teacher.yaml (entries 14
// and 31): Commands.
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
