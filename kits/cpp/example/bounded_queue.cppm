// A queue of a fixed capacity, shared by threads: push waits while it is full,
// pop while it is empty.
export module bounded_queue;

import std;

export template <typename T> class BoundedQueue {
public:
  explicit BoundedQueue(std::size_t capacity) : capacity_{capacity} {}

  void push(T value) {
    std::unique_lock lock{mutex_};
    not_full_.wait(lock, [this] { return items_.size() < capacity_; });
    items_.push_back(std::move(value));
    not_empty_.notify_one();
  }

  T pop() {
    std::unique_lock lock{mutex_};
    not_empty_.wait(lock, [this] { return !items_.empty(); });
    return take();
  }

  std::optional<T> try_pop() {
    std::scoped_lock lock{mutex_};
    if (items_.empty()) {
      return std::nullopt;
    }
    return take();
  }

  std::size_t size() const {
    std::scoped_lock lock{mutex_};
    return items_.size();
  }

private:
  // Takes the first item, the lock held.
  T take() {
    T value = std::move(items_.front());
    items_.pop_front();
    not_full_.notify_one();
    return value;
  }

  std::size_t capacity_;
  mutable std::mutex mutex_;
  std::condition_variable not_full_;
  std::condition_variable not_empty_;
  std::deque<T> items_;
};
