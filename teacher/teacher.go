// Package teacher is gradus's teacher (DECISIONS.md, entry 9): a folder with a prompt, embedded into
// the binary. Its prompt is the system prompt of a course's chat, from the request to the goal
// confirmed (entry 29). It is the same for every subject: before the goal no kit is chosen, and a
// subject's own prompt — its practices, how it is verified — comes with the kit. What the model
// may run, teacher.yaml, comes with the execution (entry 14).
package teacher

import _ "embed"

// Prompt is the teacher's prompt: who the tutor is, where the course stands, and what the chat's
// tools are for. How to teach is the model's (entry 3).
//
//go:embed prompt.md
var Prompt string
