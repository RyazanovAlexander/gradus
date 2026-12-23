package kits

// Retired are the ids of the kits the binary once had and has no more: a kit taken out of this folder,
// or the old id of one renamed (DECISIONS.md, entry 41). What Docker holds of them for the learner leaves
// it after the next build that ends well. An id gradus finds in Docker and does not know is no sign
// that its kit is gone: it is as well a kit of a newer gradus, of another branch or of the tests, whose
// image may have taken hours to build. So only an id written here is removed, and one forgotten stays
// on the disk. `just ci-image` fails on a kit whose folder main has, the branch has not, and which is not here.
//
// The image of a kit renamed leaves too, and the one of the new id is built from BuildKit's cache, as
// long as the cache holds its steps.
var Retired = []string{}
