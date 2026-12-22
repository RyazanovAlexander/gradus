"""Scaled dot-product attention, written by hand with NumPy."""

import numpy as np
from numpy.typing import NDArray


def attention(
    q: NDArray[np.float64],
    k: NDArray[np.float64],
    v: NDArray[np.float64],
    causal: bool = False,
) -> NDArray[np.float64]:
    """Mixes the rows of v, each query by the softmax of its scores against the keys.

    A causal attention lets a position see itself and the positions before it alone.
    """
    scores = q @ k.swapaxes(-1, -2) / np.sqrt(q.shape[-1])
    if causal:
        n = scores.shape[-1]
        scores = np.where(np.tril(np.ones((n, n), dtype=bool)), scores, -np.inf)
    scores = scores - scores.max(axis=-1, keepdims=True)
    weights = np.exp(scores)
    weights /= weights.sum(axis=-1, keepdims=True)
    return weights @ v
