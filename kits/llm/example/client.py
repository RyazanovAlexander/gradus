"""A client of the instruct model of the course's container: an answer in the shape of a class."""

from openai import OpenAI
from pydantic import BaseModel


class Capital(BaseModel):
    country: str
    city: str


def ask_capital(country: str) -> Capital:
    """Asks the model the capital of a country, its answer held to the schema of Capital."""
    # The address is OPENAI_BASE_URL's; llama-server checks no key, but the client wants one.
    client = OpenAI(api_key="local")
    completion = client.chat.completions.parse(
        model="qwen3-0.6b",
        messages=[
            {"role": "system", "content": "Answer with the country and its capital city."},
            {"role": "user", "content": f"What is the capital of {country}?"},
        ],
        response_format=Capital,
        temperature=0,
        seed=0,
        max_tokens=100,
    )
    answer = completion.choices[0].message.parsed
    if answer is None:
        raise ValueError(f"the model gave no answer: {completion.choices[0].message.content!r}")
    return answer
