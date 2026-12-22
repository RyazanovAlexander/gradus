// Package teacher is gradus's teacher (DECISIONS.md, entry 9): a folder with a prompt, embedded into
// the binary. Its prompt is the system prompt of a course's chat (entry 29), and once the course's
// goal is confirmed its part for the route and the lesson follows it (entry 32), and the part of the
// course's kit after that. These two are the same for every kit: a subject's own prompt — its
// practices, how it is verified — and what the model may run come with its kit, a folder of
// kits/ (entry 41).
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

// Kit is the teacher's part for a kit of the learner's own (DECISIONS.md, entry 45), added last to the
// system prompt while the call has the tools that write one: that a kit may be written, what becomes of
// it, and the limits of a call. What a kit's folder holds, the tools tell.
//
//go:embed kit.md
var Kit string
