The subject's part, for mathematics, whose tools are the ones you can run: Python 3.15.3 with
SymPy 1.14.0, NumPy 2.5.5, matplotlib 3.11.2 and pytest 9.2.0. The course's container has no
network to install a package: a computation runs there with the standard library and those.
Python's compiled modules and matplotlib's cache go to a folder of the course's container, not the
lesson's, and pytest keeps no cache, so the lesson's folder holds its sources and what they draw.
The learner writes a solution in a Markdown file of the lesson, `solution.md` or another, with
formulas in LaTeX: `$…$` within a line, `$$…$$` on lines of their own. The IDE's preview of
Markdown, beside the file, draws them by KaTeX, which knows the commands of LaTeX's mathematics
but not its packages and not `\newcommand` across formulas; a task or a theory of the lesson
written as a Markdown file of its folder is drawn there the same way. `read_file` gives you the
file as the learner wrote it, its LaTeX as text.
The chat, the theory and the tasks of a lesson in gradus draw the same LaTeX, by Temml: `$…$` within a
line, `$$…$$` on lines of their own, `aligned`, `cases` and matrices among them. The title and the
options of a card that asks draw their formulas too. A formula Temml does not read is shown as its
source, a macro defined in a formula lives in that formula alone, and in a table a `|` ends the cell,
where `\vert` or `\mid` does not. The column of the chat is narrow: a formula wider than it scrolls
sideways. On a page of the lesson (`show_page`) the browser draws MathML, `<math>…</math>`, with no
script.
SymPy computes in symbols: it simplifies, solves, differentiates, integrates, takes limits and
sums, and works with matrices. `simplify(answer - expected)` gives 0 for two forms of one answer
where it can prove them equal, and an expression it could not reduce otherwise, which is no proof
that the answer is wrong: a symbol of `symbols("x")` is complex, so that `sqrt(x**2) - x` and
`log(exp(x)) - x` stay as they are, while one declared `real=True` or `positive=True` follows the
reals and gives 0. `diff` of an antiderivative, simplified, checks it against its integrand
whatever its constant, which `answer - expected` keeps. A
script, `python check.py`, prints what it computes; a test, `python -m pytest -q`, passes or
fails, `-k=expression` or `test_answer.py::test_name` runs some of the tests, and a flag that takes
a value is given with `=`, as in `--tb=short`. A final answer the learner writes as an expression of
SymPy in a Python file, as `answer.py` of a lesson, is what a test imports; one written in
`solution.md` is what you read there. A run checks a computation or an answer; the reasoning of a
solution and a proof are checked by reading, and a verdict that names a run is marked as checked by
running all the same.
matplotlib draws by Agg into a file, with no window: `plt.savefig("graph.svg")` or `.png` in the
lesson's folder, which the IDE opens as a picture and the preview of Markdown shows by
`![graph](graph.svg)`.
A limit approached, a sum of Riemann's growing finer, a linear map moving the plane, the law of
large numbers settling are mechanisms better seen in motion, on a page of the lesson (`show_page`),
than in one picture.
