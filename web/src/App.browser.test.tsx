// The interface in Chromium: the start screen and a course's chat in the frame of the screens,
// rendered by Testing Library into a real page and found there as a person with a screen reader
// would find it, by its role and its name.
import { act, cleanup, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { App } from './App';

afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
});

describe('App in the browser', () => {
    it('opens on the start screen, in one main landmark', () => {
        render(<App path="/" />);
        const heading = screen.getByRole('heading', { level: 1, name: 'Чему хотите научиться?' });
        expect(heading.checkVisibility()).toBe(true);
        expect(screen.getByRole('main').contains(heading)).toBe(true);
        expect(screen.getByRole('main').contains(screen.getByRole('textbox'))).toBe(true);
    });

    it('stands in the frame, beside the rail', () => {
        render(<App path="/" />);
        const rail = screen.getByRole('navigation', { name: 'Разделы' });
        expect(rail.nextElementSibling).toBe(screen.getByRole('main'));
        expect(screen.getByRole('button', { name: 'Открыть панель' }).checkVisibility()).toBe(true);
    });

    it('opens the chat of the course at its path, beside the rail', async () => {
        const course = { id: '2026-12-08-153012-k7f2', name: 'Go с нуля', created: '2026-12-08T15:30:12+03:00' };
        vi.stubGlobal(
            'fetch',
            vi.fn(async () => Response.json(course)),
        );
        vi.stubGlobal(
            'EventSource',
            class {
                readyState = 0;
                addEventListener() {}
                close() {}
            },
        );
        render(<App path={`/courses/${course.id}/chat`} />);
        const heading = await screen.findByRole('heading', { level: 1, name: course.name });
        expect(heading.checkVisibility()).toBe(true);
        const rail = screen.getByRole('navigation', { name: 'Разделы' });
        expect(rail.nextElementSibling?.contains(screen.getByRole('main'))).toBe(true);
        expect(screen.getByRole('textbox', { name: 'Сообщение тьютору' }).checkVisibility()).toBe(true);
    });

    it('opens the lesson of the course at its path, with no rail beside it', async () => {
        const course = { id: '2026-12-08-153012-k7f2', name: 'Go с нуля', created: '2026-12-08T15:30:12+03:00' };
        vi.stubGlobal(
            'fetch',
            vi.fn(async (url: string) =>
                Response.json(
                    url.endsWith('/route')
                        ? { goal: null, nodes: [], lesson: null, begun: false, finish: null, proposals: [] }
                        : course,
                ),
            ),
        );
        vi.stubGlobal(
            'EventSource',
            class {
                readyState = 0;
                addEventListener() {}
                close() {}
            },
        );
        render(<App path={`/courses/${course.id}/lesson`} />);
        expect(await screen.findByRole('heading', { level: 1, name: course.name })).not.toBeNull();
        expect(screen.getByRole('link', { name: 'К странице курса' }).getAttribute('href')).toBe(
            `/courses/${course.id}`,
        );
        expect(screen.getByRole('complementary', { name: 'Чат с тьютором' })).not.toBeNull();
        expect(screen.queryByRole('navigation', { name: 'Разделы' })).toBeNull();
        expect(screen.getByRole('main').getBoundingClientRect().left).toBe(0);
    });

    it('makes the chat of another course anew, with nothing of the one before', async () => {
        const sources: { url: string; listeners: Map<string, (event: Event) => void> }[] = [];
        vi.stubGlobal(
            'fetch',
            vi.fn(async (url: string) =>
                Response.json({ id: url.split('/').at(-1), name: url, created: '2026-12-08T15:30:12+03:00' }),
            ),
        );
        vi.stubGlobal(
            'EventSource',
            class {
                readyState = 0;
                listeners = new Map<string, (event: Event) => void>();
                constructor(url: string) {
                    sources.push({ url, listeners: this.listeners });
                }
                addEventListener(name: string, listener: (event: Event) => void) {
                    this.listeners.set(name, listener);
                }
                close() {}
            },
        );
        const say = (index: number, text: string) =>
            act(() =>
                sources[index]?.listeners.get('entry')?.(
                    new MessageEvent('entry', {
                        data: JSON.stringify({
                            seq: 1,
                            at: '2026-12-08T15:30:12+03:00',
                            by: 'learner',
                            type: 'course.created',
                            data: { request: text },
                        }),
                    }),
                ),
            );
        const { rerender } = render(<App path="/courses/first/chat" />);
        await vi.waitFor(() => expect(sources).toHaveLength(1));
        await say(0, 'Первый курс');
        expect(screen.getByText('Первый курс').checkVisibility()).toBe(true);
        rerender(<App path="/courses/second/chat" />);
        await vi.waitFor(() => expect(sources).toHaveLength(2));
        expect(sources[1]?.url).toBe('/api/courses/second/events');
        expect(screen.queryByText('Первый курс')).toBeNull();
        await say(1, 'Второй курс');
        expect(screen.getByText('Второй курс').checkVisibility()).toBe(true);
    });
});
