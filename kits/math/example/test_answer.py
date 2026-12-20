import numpy as np
from sympy import diff, exp, simplify

from answer import antiderivative, x


def test_derivative_is_the_integrand() -> None:
    """The answer differentiates back to x·eˣ, in symbols."""
    assert simplify(diff(antiderivative, x) - x * exp(x)) == 0


def test_definite_integral_from_zero_to_one() -> None:
    """The answer's difference on [0, 1] is the integral that the trapezoid rule computes in
    numbers."""
    xs = np.linspace(0.0, 1.0, 10_001)
    numeric = np.trapezoid(xs * np.exp(xs), xs)
    exact = float(antiderivative.subs(x, 1) - antiderivative.subs(x, 0))
    assert exact == 1.0
    assert abs(numeric - exact) < 1e-6
