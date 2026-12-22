package kits

// OnStep has the registry call step before each thing that changes the learner's folder, a draft or the
// marks: it stops gradus there by a panic, or refuses the step by an error.
func (r *Registry) OnStep(step func(what string) error) { r.step = step }
