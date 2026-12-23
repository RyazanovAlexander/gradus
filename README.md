# gradus

[![CI](https://github.com/RyazanovAlexander/gradus/actions/workflows/ci.yml/badge.svg)](https://github.com/RyazanovAlexander/gradus/actions/workflows/ci.yml)
[![CodeQL](https://github.com/RyazanovAlexander/gradus/actions/workflows/codeql.yml/badge.svg)](https://github.com/RyazanovAlexander/gradus/actions/workflows/codeql.yml)
[![Coverage](https://codecov.io/gh/RyazanovAlexander/gradus/branch/main/graph/badge.svg)](https://codecov.io/gh/RyazanovAlexander/gradus)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/RyazanovAlexander/gradus/badge)](https://scorecard.dev/viewer/?uri=github.com/RyazanovAlexander/gradus)
[![Go version](https://img.shields.io/github/go-mod/go-version/RyazanovAlexander/gradus)](go.mod)
[![License](https://img.shields.io/github/license/RyazanovAlexander/gradus)](LICENSE)

[![Code Smells](https://sonarcloud.io/api/project_badges/measure?project=RyazanovAlexander_gradus&metric=code_smells)](https://sonarcloud.io/summary/new_code?id=RyazanovAlexander_gradus)
[![Reliability Rating](https://sonarcloud.io/api/project_badges/measure?project=RyazanovAlexander_gradus&metric=reliability_rating)](https://sonarcloud.io/summary/new_code?id=RyazanovAlexander_gradus)
[![Security Rating](https://sonarcloud.io/api/project_badges/measure?project=RyazanovAlexander_gradus&metric=security_rating)](https://sonarcloud.io/summary/new_code?id=RyazanovAlexander_gradus)
[![Maintainability Rating](https://sonarcloud.io/api/project_badges/measure?project=RyazanovAlexander_gradus&metric=sqale_rating)](https://sonarcloud.io/summary/new_code?id=RyazanovAlexander_gradus)
[![Vulnerabilities](https://sonarcloud.io/api/project_badges/measure?project=RyazanovAlexander_gradus&metric=vulnerabilities)](https://sonarcloud.io/summary/new_code?id=RyazanovAlexander_gradus)

Local AI tutor with a living learning graph. Small steps: a bit of theory, then hands-on practice in an IDE in your browser. The LLM checks your work and reshapes the path as you go.

## Running it

`just run` in the dev container builds gradus and starts it:

```
gradus is at http://127.0.0.1:8158/?token=6f0c… — Ctrl+C stops it.
The courses are kept in /home/you/.local/share/gradus/courses.
The model is called through Claude Code, the learner's own, with its own model.
```

Open the first line's address once in your browser. The token in it keeps other users of the
machine out: the browser remembers it, so after that a bookmark of `http://127.0.0.1:8158/` works, also
after gradus is started again. The token is kept in the file `token` of the folder of courses, for you
alone; delete the file and start gradus again to have another.
