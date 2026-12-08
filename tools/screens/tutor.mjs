// A tutor for the comparison of the chat with the mockup: an OpenAI-compatible API on 127.0.0.1,
// which answers the learner with the tutor's words of draft/mockup/Main.dc.html, one after another,
// by how many turns the learner has had. gradus calls it as it calls any API of the format, with
// -provider openai and -base-url (DECISIONS.md, entry 27), so the chat it draws is the one a real
// model would make of the same words. It takes no package and keeps nothing.
//
// Run alone, it listens on the port it is given, 8159 by default, for gradus run by hand:
//
//     node tools/screens/tutor.mjs [port]
//     just run -provider openai -base-url http://127.0.0.1:8159/v1 -model mockup

import { once } from 'node:events';
import http from 'node:http';
import { pathToFileURL } from 'node:url';

/** What the tutor says, in the order of the mockup: the answer to the learner's first turn, then to the second. */
export const ANSWERS = [
    'Чтобы не тратить время на знакомое, оцените, насколько уверенно вы владеете каждой темой. Это ваша оценка: в журнал она попадёт с пометкой «со слов».',
    'Вот как я понял задачу. Проверьте и поправьте, если что-то не так: от этого зависит маршрут.',
];

/** The learner's words of the mockup: the request, then the message. */
export const REQUEST =
    'Составь мне курс по конкурентности в Go от азов до продвинутого уровня. Это нужно для собеседования на позицию Staff Golang.';
export const MESSAGE = 'Пишу сервисы на Go, но детектор гонок запускаю редко.';

/** The name of the model the tutor says it is. */
export const MODEL = 'mockup';

/** The pieces an answer is streamed in: its words, each with the space after it. */
export function pieces(text) {
    return text.match(/\S+\s*/g) ?? [];
}

/**
 * The server of the tutor. POST /v1/chat/completions answers the next words by the number of the
 * learner's turns, `user`, in the request, as a stream of the format's chunks; a request of no
 * stream, or past the words there are, is refused, 400; any other path is 404.
 */
export function createTutor() {
    return http.createServer(async (request, response) => {
        if (request.method !== 'POST' || request.url !== '/v1/chat/completions') {
            response.writeHead(404, { 'Content-Type': 'application/json' });
            response.end(JSON.stringify({ error: { message: `no ${request.method} ${request.url}` } }));
            return;
        }
        let body;
        try {
            const chunks = [];
            for await (const chunk of request) {
                chunks.push(chunk);
            }
            body = JSON.parse(Buffer.concat(chunks).toString('utf8'));
        } catch {
            body = null;
        }
        const turns = Array.isArray(body?.messages) ? body.messages.filter((m) => m?.role === 'user').length : 0;
        const answer = ANSWERS[turns - 1];
        if (body?.stream !== true || answer === undefined) {
            response.writeHead(400, { 'Content-Type': 'application/json' });
            response.end(
                JSON.stringify({ error: { message: `no answer to ${turns} turns of the learner, streamed` } }),
            );
            return;
        }
        response.writeHead(200, { 'Content-Type': 'text/event-stream' });
        const send = (data) => response.write(`data: ${typeof data === 'string' ? data : JSON.stringify(data)}\n\n`);
        for (const piece of pieces(answer)) {
            send({ model: MODEL, choices: [{ index: 0, delta: { content: piece }, finish_reason: null }] });
        }
        send({ model: MODEL, choices: [{ index: 0, delta: {}, finish_reason: 'stop' }] });
        send('[DONE]');
        response.end();
    });
}

/** The tutor on a port of 127.0.0.1, 0 for a free one: its base URL, for -base-url, and how to stop it. */
export async function serveTutor(port = 0) {
    const server = createTutor();
    server.listen(port, '127.0.0.1');
    await once(server, 'listening');
    return {
        baseURL: `http://127.0.0.1:${server.address().port}/v1`,
        close: () => {
            server.closeAllConnections();
            return new Promise((resolve) => server.close(() => resolve()));
        },
    };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
    const { baseURL } = await serveTutor(Number(process.argv[2] ?? 8159));
    console.log(`the tutor of the mockup is at ${baseURL}`);
}
