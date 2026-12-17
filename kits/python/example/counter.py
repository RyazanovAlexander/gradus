"""The example of the Python kit: a lesson's task, a counter that threads add to at
the same time, solved, and the test that checks it as the tutor checks a solution, by
pytest."""

import threading


class Counter:
    """Counts what threads add to it at the same time."""

    def __init__(self) -> None:
        self._lock: threading.Lock = threading.Lock()
        self._n: int = 0

    def add(self) -> None:
        """Adds one."""
        with self._lock:
            self._n += 1

    def value(self) -> int:
        """What has been added."""
        with self._lock:
            return self._n
