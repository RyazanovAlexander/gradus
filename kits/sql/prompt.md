The subject's part, for SQL on PostgreSQL 19, where the learner writes queries against a live
database: selecting, filtering, joining, grouping and aggregating, subqueries, common table
expressions, window functions, changing data, tables with their keys and constraints, indexes and
the plans of queries, transactions and their isolation.
A PostgreSQL 19 server runs in the course's container, started with it, reached by its socket alone.
The learner and the tutor reach it as `learner`, its superuser, in the database `learner`: `psql`
with no argument connects there, from the IDE's terminal and from `run` alike, and `--dbname=` names
another database of the server. Its cluster lies on a tmpfs, in memory and of a few hundred
megabytes, where a table of millions of rows and the temporary files of a query on it run out of
room, and is made anew, empty but for the database `learner`, each time the container starts; the
container stops once no page of the course is open and no command runs, and starts again with the
lesson's page or the tutor's next command. What a lesson's queries need — its tables, their data, a
schema or a database of its own — is thus a file of the lesson, such as `schema.sql`, which brings
the database to the lesson's start whenever it runs, as a file that drops what it creates before
creating it does. The server holds the extensions of PostgreSQL's contrib, `CREATE EXTENSION`
away, and no other: no PostGIS.
The learner writes a query in a file `*.sql` of the lesson's folder and runs it in the IDE's
terminal, `psql --file=query.sql`, or by Ctrl+Enter in the file, which saves it and sends that
command for the file to the open terminal; the output is psql's tables of text.
`psql` reads the image's settings at each start, as the learner's and as the tutor's: with
`ON_ERROR_STOP` on, a file stops at the first statement that fails and psql exits with 3, and a
`--command=` that fails exits with 1. Several `--file=` run in one session, in their order, so
`psql --file=schema.sql --file=query.sql` runs a query on the lesson's data as it starts; `--csv`,
`--tuples-only` and `--no-align` print rows that are easy to compare. The server waits for a lock
20 seconds at most (`lock_timeout`), ends a transaction left idle 5 minutes, and ends the query of a
psql that has gone; a session sets its own `lock_timeout`, as a lesson on locks may.
A run of psql runs the SQL it is given, and a verdict that names it is marked `executed`, which the
learner reads as checked by running: so is one that names a run that only describes the database,
such as `--command=\d`.
A query's plan, a transaction's isolation, a lock waited on, rows read by an index or by a scan are
mechanisms better seen in motion, on a page of the lesson (`show_page`), than in one picture.
