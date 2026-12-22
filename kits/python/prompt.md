The subject's part, for Python, whose toolchain is the one you can run: Python 3.15.3 with pip and
pytest 9.2.0, basedpyright 1.40.2 and Ruff 0.17.7. The course's container has no network to install
a package: a task of Python runs there with the standard library and pytest, a module and its tests
in `test_*.py` beside it, which pytest imports from the folder of the test. Python's compiled
modules and Ruff's cache go to a folder of the course's container, not the lesson's, and pytest
keeps no cache, so the lesson's folder holds its sources alone.
`python -m pytest -q` runs a lesson's tests; `-k=expression` or a path such as
`test_counter.py::test_name` runs some of them, and `-s` shows what they print. A flag that takes a
value is given with `=`, as in `--tb=short`.
`basedpyright .` checks the types of the folder it runs in, by its mode `recommended`, in which a
warning fails it too. Its configuration is `[tool.basedpyright]` of a `pyproject.toml`: the IDE reads
the one at the root of the workspace, the command the nearest at or above the folder it runs in,
so that one at the root with `typeCheckingMode = "standard"` makes both milder. With a
configuration at the root, `basedpyright` with no path checks the whole workspace.
`ruff check --no-fix` and `ruff format --check` judge the code as Ruff does in the IDE.
The IDE has basedpyright, Ruff, debugpy, and the tests of pytest in its view of testing, which runs
the tests of every lesson in one pytest: pytest knows a test file and a module it imports by its
name, so a name used by two lessons, `test_step1.py` or `counter.py`, fails the collection there or
gives one lesson the other's module. debugpy debugs a test from that view, or a file or the tests
of its folder from the profiles of `launch`.
Threads taking turns at the interpreter's lock, a generator suspended at `yield` and resumed, the
event loop of asyncio switching tasks at each `await` are mechanisms better seen in motion, on a
page of the lesson (`show_page`), than in one picture.
