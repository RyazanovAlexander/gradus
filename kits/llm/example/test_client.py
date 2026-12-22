from client import Capital, ask_capital


def test_the_answer_has_the_shape_of_the_class() -> None:
    """The schema holds the answer's shape, not its truth: a small model may name a wrong city."""
    answer = ask_capital("France")
    assert isinstance(answer, Capital)
    assert answer.city.strip()


def test_the_same_question_gets_the_same_answer() -> None:
    """At temperature 0 the model takes the likeliest token each time."""
    first = ask_capital("Japan")
    second = ask_capital("Japan")
    assert first == second
