# The image of the kit of the tests: its one program, abacus, built here from its source, and a file
# of beads — no shell, no timeout, no IDE, no other program —, so that a test proves gradus builds
# and runs an image of which it requires nothing (DECISIONS.md, entry 41). The program is built in
# a stage of its own on Go's image, by tag and digest, with no module and no other download; the
# image is scratch with the program and the beads. Its start is the program alone, which lasts while
# its standard input is open. Two stages: BuildKit numbers the steps of each, and the card of a
# build names them by its own line; the step of the beads has a mark, the others none.
FROM golang:1.27.5-alpine@sha256:5f45016684b61f62471a0fb44e9f5db16a4583df2cd2897c8e601123415c124d AS build
WORKDIR /src
COPY abacus.go .
RUN CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-trimpath go build -o /abacus abacus.go

FROM scratch
COPY --from=build /abacus /usr/local/bin/abacus
# step: Костяшки
COPY beads.txt /abacus/beads.txt
WORKDIR /abacus
ENV PATH=/usr/local/bin
CMD ["abacus"]
