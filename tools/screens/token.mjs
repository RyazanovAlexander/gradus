// gradus's token (DECISIONS.md, entry 46) as the comparison brings it: gradus lets in whoever has it, and
// prints it in its address. startGradus keeps it here by the address of its gradus; `ask` sends it with a
// request of Node's, and `contextFor` gives a browser's context the cookie a learner's browser has once
// it opened that address.

/** The token of each gradus started, by its origin. */
const tokens = new Map();

/** Keeps the token of the gradus at `url`. */
export function keepToken(url, token) {
    tokens.set(new URL(url).origin, token);
}

/** fetch of a page or of the API of the gradus at the address, with its token. */
export function ask(address, options = {}) {
    const token = tokens.get(new URL(address).origin);
    return fetch(address, {
        ...options,
        headers: { ...options.headers, ...(token && { Authorization: `Bearer ${token}` }) },
    });
}

/** A new context of `browser` let into the gradus at `url`; of another server, the mockup's, a plain one. */
export async function contextFor(browser, url, options) {
    const { origin } = new URL(url);
    const context = await browser.newContext(options);
    const token = tokens.get(origin);
    if (token) {
        // The context keeps the cookies its own requests are given.
        const answer = await context.request.get(`${origin}/?token=${token}`);
        if (!answer.ok()) {
            await context.close();
            throw new Error(`gradus at ${origin} did not take its token: ${answer.status()}`);
        }
    }
    return context;
}
