"""The answer of the task: an antiderivative of x·eˣ, as an expression of SymPy."""

from sympy import exp, symbols

x = symbols("x")
antiderivative = (x - 1) * exp(x)
