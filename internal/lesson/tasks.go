package lesson

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/route"
)

// The tasks of a lesson (DECISIONS.md, entry 40) are the steps of start_lesson, given one at a time:
// the learner sees those done or skipped and the current one, the first that is neither; the check
// hands in the current task, and the verdict is on it — right, it is done and the next is current;
// on the last, the lesson is closed —, and the skip skips it. A lesson of no steps is one task, its
// verdict on the lesson whole, as before.

// Progress is how far the learner has come through the tasks of a lesson: one mark a task, whether a
// verdict found it right, Done, and whether the learner skipped it, Skipped — none for a lesson of no
// steps —; and whether a verdict that a task is right rested on runs.
type Progress struct {
	Done     []bool
	Skipped  []bool
	executed bool
}

// progressOf is the progress of a lesson of n tasks before any is done.
func progressOf(n int) Progress {
	if n == 0 {
		return Progress{}
	}
	return Progress{Done: make([]bool, n), Skipped: make([]bool, n)}
}

// Current is the index, from 0, of the current task: the first neither done nor skipped; the number
// of the tasks when none is left, so 0 for a lesson of no steps.
func (p Progress) Current() int {
	for i := range p.Done {
		if !p.Done[i] && !p.Skipped[i] {
			return i
		}
	}
	return len(p.Done)
}

// Task is the current task by its number from 1, which the check, the verdict and the skip are on:
// 0 for a lesson of no steps, and for one an earlier gradus's verdict marked every step of while it
// left it open — no task is left, so the lesson is one task again, judged and skipped whole.
func (p Progress) Task() int {
	if c := p.Current(); c < len(p.Done) {
		return c + 1
	}
	return 0
}

// clone is p with marks of its own.
func (p Progress) clone() Progress {
	p.Done = slices.Clone(p.Done)
	p.Skipped = slices.Clone(p.Skipped)
	return p
}

// Given is a verdict on a lesson, as the lesson's history keeps it: the verdict, and the task it is
// on, by its number from 1 — 0 for a verdict on the lesson whole: on a lesson of no steps, or one
// given by an earlier gradus, which judged the lesson whole and marked its steps.
type Given struct {
	route.Verdict
	Task int
}

// take applies the verdict to the lesson of n tasks whose progress is p, and gives how it closes the
// lesson — empty while it stays open — and the verdict the lesson's node takes, if it takes one.
// marks are the steps an earlier gradus's verdict marked, one for each task, or none.
//
// A verdict on the lesson whole is the node's, and closes the lesson when it is right. A verdict on
// a task that is wrong is the node's too, and leaves the task current; one that is right marks the
// task done, and on the last task left closes the lesson: right when no task was skipped, and the
// node takes it then, executed if a verdict that a task is right rested on runs, judged if none did;
// skipped when one was, and the node takes nothing from it.
func take(p *Progress, n int, g Given, marks []bool) (string, *route.Verdict) {
	v := g.Verdict
	if g.Task == 0 {
		if len(marks) > 0 && len(marks) == n {
			p.Done = slices.Clone(marks)
		}
		if v.Passed {
			return ClosedRight, &v
		}
		return "", &v
	}
	k := g.Task - 1
	if k >= n {
		return "", nil
	}
	if !v.Passed {
		return "", &v
	}
	p.Done[k] = true
	if v.Mark == route.Executed {
		p.executed = true
	}
	if p.Current() < n {
		return "", nil
	}
	if slices.Contains(p.Skipped, true) {
		return ClosedSkipped, nil
	}
	v.Mark = route.Judged
	if p.executed {
		v.Mark = route.Executed
	}
	return ClosedRight, &v
}

// skipTask applies the learner's skip of the task numbered step, from 1, to the lesson of n tasks
// whose progress is p, and gives how it closes the lesson: a skip of the lesson whole — step 0, on a
// lesson of no steps or written by an earlier gradus — closes it, and a skip of a task closes it on
// the last task left.
func skipTask(p *Progress, n, step int) string {
	if step == 0 || n == 0 {
		return ClosedSkipped
	}
	if step > n {
		return ""
	}
	p.Skipped[step-1] = true
	if p.Current() < n {
		return ""
	}
	return ClosedSkipped
}

// onTask is what the result of a verdict on a task says after the folder of its lesson: the task,
// by its number from 1, and how many the lesson has.
const onTask = ", on its task %d of %d:"

// VerdictTask is the task the result of a verdict kept is on, by its number from 1, and how many
// the lesson has: a verdict on the lesson whole, or a result of an earlier gradus, names none.
func VerdictTask(result string) (task, of int, ok bool) {
	rest, ok := strings.CutPrefix(result, keptOn)
	if !ok {
		return 0, 0, false
	}
	decoder := json.NewDecoder(strings.NewReader(rest))
	var dir string
	if decoder.Decode(&dir) != nil {
		return 0, 0, false
	}
	after := rest[decoder.InputOffset():]
	if _, err := fmt.Sscanf(after, onTask, &task, &of); err != nil || task < 1 || task > of {
		return 0, 0, false
	}
	return task, of, true
}
