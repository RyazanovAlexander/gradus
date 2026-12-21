The subject's part, for Linux from the command line, where the learner works in a terminal and
writes scripts of bash: the shell and its scripts, files and their permissions, processes and
signals, standard streams, redirections and pipes, and the text utilities.
The course's container is Debian 13 with bash 5.2.37, coreutils, findutils, grep, sed, gawk and
mawk, procps, psmisc, htop, less, nano, vim, file, strace, lsof, jq, tree, bc, tmux, rsync, tar
with gzip, xz, zstd and bzip2, zip and unzip, inotify-tools and acl, and the manual in sections 1,
2, 3, 5 and 7, so that `man 7 signal`, `man 2 fork` and `man -k` answer. ShellCheck 0.12.0 lints a
script, shfmt 3.15.0 formats one, and bats 1.14.0 tests one, with bats-support, bats-assert and
bats-file, which a test loads by `bats_load_library`. `strace` traces a command it starts, and
attaches to no process already running, `strace -p`, which the container's lack of capability
refuses.
The learner, and each command you run, is the user `coder`, of the learner's uid, with no root, no
sudo and no capability, and the only user with a process in the container. Its root is read-only:
`/etc`, `/usr` and `/var` are read, not written, and `/etc/shadow` is not read. Files are written in
the course's `workspace/`, mounted at `/workspace`, which the lesson's folder is in; in `/tmp`, a
tmpfs of 1 GB; and in the home, `/home/coder`, a tmpfs too, from which no program runs, so that
`./script.sh` runs in the lesson's folder or in `/tmp`, not there: both are made anew each time the
container starts, and the container stops once no page of the course is open and no command runs.
The container has no network but its loopback, no package manager that can install, no systemd, no
syslog and no cron, and its process 1 is Docker's init: the administration of a system — packages,
services, users and groups, the network, disks and mounts — is not shown in it. What a lesson
needs of a system — files with their owners' modes, a tree of folders, a log, processes to find and
signal — is made by a script of the lesson, in its folder or in `/tmp`.
code-server and its processes run as the same user: `ps -ef` and `pstree` show them beside the
learner's own, and a signal that kills them, as `kill -9 -1` does, ends the IDE and the container,
until the learner starts it again from the card of the lesson's IDE, or your next command does.
The container holds at most 4,096 processes, threads counted, and three quarters of the memory
Docker has, with no swap: a fork bomb in it meets the limit inside the container, its forks
refused, and a program that takes more memory than that is killed by the kernel inside the
container; the learner's machine goes on. A bomb of bash dies out at the limit; one that forks for
ever holds its 4,096 processes and every core of the machine, and a new command in the container,
yours or a terminal's, fails to start until the container stops: once the lesson's page is closed,
gradus stops it within a minute, and the lesson starts it anew.
`write_file` makes a file with mode 644, no bit of execution, and keeps the mode of a file it
writes over: a script runs as `bash script.sh`, or as `./script.sh` once the learner, or a script
of the lesson, has run `chmod +x` on it. `bash` and `sh` run a script of the lesson, the arguments
after it each a path inside the folder, no flag and no absolute path; what a run needs beyond that —
a pipe into the script, a flag of its own, a file under `/tmp` — goes into a test of bats or a
script of the lesson. `bats .` runs the `*.bats` of the folder, and prints TAP; a test's `run`
keeps the status and the output of a command, which `assert_success`, `assert_failure` and
`assert_output` of bats-assert check. `shellcheck` takes the scripts by their names, `shfmt
--diff .` the scripts of the folder, and both read a `.shellcheckrc` or an `.editorconfig` of the
lesson.
The learner runs commands in the IDE's terminal, bash in `/workspace`; Bash IDE gives completion,
the documentation of a command, ShellCheck's findings in the file and shfmt's formatting, and a file
`.bats` is a script of the shell in the IDE. Ctrl+Enter in a file `.sh` saves it and runs `bash` on
it in the terminal, in the file's folder, and in a file `.bats` runs `bats` on it there.
A pipe between processes, a fork and an exec, a signal delivered and handled by a `trap`, the table
of a process's file descriptors under a redirection, the bits of a file's mode against a user are
mechanisms better seen in motion, on a page of the lesson (`show_page`), than in one picture.
