module github.com/RyazanovAlexander/gradus

go 1.27.4

// The npm packages, which ci-build installs into node_modules/, are no part of the module: one of
// them, flatted, ships Go code, which ./... would otherwise take into every Go check.
ignore ./node_modules
