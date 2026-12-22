// The example of the TypeScript kit: a lesson's task, a counter that asynchronous tasks add to at
// the same time, solved, and the test that checks it as the tutor checks a solution, by node:test.

/** Counts what asynchronous tasks add to it at the same time. */
export class Counter {
    #n = 0;
    #last: Promise<void> = Promise.resolve();

    /** Adds one, after every addition begun before it: each reads, awaits and writes in turn. */
    add(): Promise<void> {
        const next = this.#last.then(async () => {
            const n = this.#n;
            await Promise.resolve();
            this.#n = n + 1;
        });
        this.#last = next;
        return next;
    }

    /** What has been added. */
    value(): number {
        return this.#n;
    }
}
