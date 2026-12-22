import math

import numpy as np
import torch
from attention import attention


def test_two_tokens_by_hand() -> None:
    """Two tokens, each its own key: the weights are the softmax of 1/√2 and 0."""
    q = np.array([[1.0, 0.0], [0.0, 1.0]])
    v = np.array([[1.0, 2.0], [3.0, 4.0]])
    near = math.exp(1 / math.sqrt(2)) / (math.exp(1 / math.sqrt(2)) + 1)
    expected = np.array(
        [
            [near * 1 + (1 - near) * 3, near * 2 + (1 - near) * 4],
            [(1 - near) * 1 + near * 3, (1 - near) * 2 + near * 4],
        ]
    )
    assert np.allclose(attention(q, q, v), expected)


def test_the_first_token_sees_itself_alone() -> None:
    rng = np.random.default_rng(0)
    q, k, v = (rng.standard_normal((5, 8)) for _ in range(3))
    assert np.allclose(attention(q, k, v, causal=True)[0], v[0])


def test_as_pytorch_computes_it() -> None:
    torch.manual_seed(0)
    q, k, v = (torch.randn(2, 6, 8, dtype=torch.float64) for _ in range(3))
    expected = torch.nn.functional.scaled_dot_product_attention(q, k, v, is_causal=True)
    assert np.allclose(attention(q.numpy(), k.numpy(), v.numpy(), causal=True), expected.numpy())
