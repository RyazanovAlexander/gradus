# Solution

By parts, $\int u\,dv = u\,v - \int v\,du$, with

$$
u = x, \qquad dv = e^{x}\,dx, \qquad du = dx, \qquad v = e^{x}.
$$

Then

$$
\int x\,e^{x}\,dx = x\,e^{x} - \int e^{x}\,dx = x\,e^{x} - e^{x} + C = (x - 1)\,e^{x} + C.
$$

Check: $\bigl((x - 1)\,e^{x}\bigr)' = e^{x} + (x - 1)\,e^{x} = x\,e^{x}$.

On $[0, 1]$: $\int_0^1 x\,e^{x}\,dx = \bigl[(x - 1)\,e^{x}\bigr]_0^1 = 0 - (-1) = 1$.
