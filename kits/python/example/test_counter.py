import threading

from counter import Counter


def test_add_from_many_threads() -> None:
    """Threads that add at the same time, as the counter's use would, lose no
    addition."""
    counter = Counter()

    def add_many() -> None:
        for _ in range(1000):
            counter.add()

    threads = [threading.Thread(target=add_many) for _ in range(64)]
    for thread in threads:
        thread.start()
    for thread in threads:
        thread.join()
    assert counter.value() == 64000
