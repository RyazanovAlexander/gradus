The subject's part, for large language models, whose toolchain is the one you can run: Python
3.15.3 with pip and pytest 9.2.0, basedpyright 1.40.2 and Ruff 0.17.7, as the Python kit has them;
NumPy 2.5.5, PyTorch 2.16.0 built for the CPU, with no CUDA, and matplotlib 3.11.2; the client
openai 3.74.1 with pydantic 2.14.4; and llama.cpp 1.2.0. The course's container has no network:
no package is installed there, and no API outside it is reached — the two models of the image,
below, are the ones a lesson's code calls. Python's compiled modules, Ruff's cache and
matplotlib's go to a folder of the course's container, not the lesson's, and pytest keeps no
cache, so the lesson's folder holds its sources and what they draw.
`python -m pytest -q` runs a lesson's tests; `-k=expression` or a path such as
`test_attention.py::test_name` runs some of them, and `-s` shows what they print. A flag that takes
a value is given with `=`, as in `--tb=short`. `python train.py` runs a script of the lesson.
`basedpyright .`, `ruff check --no-fix` and `ruff format --check` judge the code as the IDE does,
as in the Python kit. A command runs for 4 minutes at most.
From the inside. The corpus of the image is Tiny Shakespeare,
`$LLM_HOME/corpus/tinyshakespeare.txt`, 1 115 394 characters of Shakespeare's plays in English,
65 distinct ones, which a lesson reads by `os.environ["LLM_HOME"]`; a lesson may write a corpus of
its own into its folder too. PyTorch runs on the CPU alone, with a thread for each physical core.
The times below were measured on a recent CPU of 10 cores and 20 threads; fewer cores take longer.
A step of training of a character-level GPT of about 0.8 million parameters — 4 layers, 4 heads,
128 dimensions, a context of 64, a batch of 32 — takes about 50 ms there, and 70 ms on 4 threads:
200 steps take its loss from 4.35 to about 2.05 in 10 seconds. A few hundred steps
fit a run, and a test of training takes a few steps and a threshold of the loss.
`torch.manual_seed(0)` makes a run repeat itself on one machine, whatever the number of threads.
`plt.savefig("loss.svg")` draws a curve of the loss into the lesson's folder, which the IDE opens
as a picture.
From the outside. llama-server serves two models in the course's container, each by an API like
OpenAI's, on the container's loopback, from its start; both load in about a second, and the IDE
answers once they do, or after 40 seconds if one loads longer, which answers 503 until it is
loaded.
Qwen3-0.6B, a small instruct model of Qwen that knows many languages, quantized to 8 bits, is at
`http://127.0.0.1:8080/v1`, the container's `OPENAI_BASE_URL`, which `OpenAI(api_key="local")` of
the client openai takes by default — llama-server checks no key, and the client wants one —, by
the name `qwen3-0.6b`, in a context of 8192 tokens, one request at a time. It writes about 90
tokens a second on that CPU, and reads a prompt several times faster. Its thinking is off; a request turns it on by
`extra_body={"chat_template_kwargs": {"enable_thinking": True}}`, and its thinking then takes
hundreds of tokens before the answer. `response_format` with a JSON Schema, or a class of pydantic
given to `client.chat.completions.parse`, binds the model's tokens to the schema by a grammar, so
the answer always parses, whatever its truth; `tools` gives it functions, which it may call or not.
nomic-embed-text-v2-moe, a model of embeddings that knows many languages, is at
`http://127.0.0.1:8081/v1`, the container's `LLM_EMBEDDINGS_URL`, by the name
`nomic-embed-text-v2-moe`, through `client.embeddings.create`: 768 dimensions, a text of 512
tokens at most, and the prefixes `search_query: ` and `search_document: ` before a query and a
document, which it was trained with. llama-cli, which talks to a model, and llama-tokenize, which
shows the tokens of a text, are on the PATH of the IDE's terminal, the learner's. The models'
servers take about 1.4 GB of the machine's memory while the container runs.
At `temperature=0` the model takes its likeliest token each time, and the same request gets the
same answer on one machine, whatever the number of threads; on a processor of another kind, whose
arithmetic differs, the answer may differ from some token on. A test of a lesson checks the
learner's code — the shape of an answer, a tool called with arguments that parse, a document
retrieved, an evaluation counted —, not how clever the model is: Qwen3-0.6B is far weaker than the
models behind the APIs, gets facts wrong and follows a long instruction loosely, and a lesson that
shows its failures says which are of a small model and which of language models at all.
The chat and the theory of a lesson in gradus draw Markdown with no formulas: `$p_j$` and
`$$…$$` stay as they are written. A formula there reads as code or as text in Unicode —
softmax(z)ⱼ = exp(zⱼ) / Σₖ exp(zₖ), −log p_y —, and a derivation of several lines lies better on a
page of the lesson (`show_page`), where the browser draws MathML, `<math>…</math>`, with no script.
A head of attention weighing the tokens before it, a token sampled from the distribution as the
temperature changes it, a text split by byte-pair merges, the loss falling as a model trains are
mechanisms better seen in motion, on a page of the lesson (`show_page`), than in one picture.
