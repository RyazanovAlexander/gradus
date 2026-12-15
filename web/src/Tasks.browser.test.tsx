// The tasks of the lesson's screen (Tasks.tsx) and the tasks of the card of a lesson in the chat, in
// Chromium: the task drawn by its Markdown, the lesson's tasks one at a time (DECISIONS.md, entry
// 40) — those done or skipped, the current one, and how many come after it, hidden —, the count, and
// the actions that hand the current task in and skip it.
import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';

import './frame.css';
import './lesson.css';
import './chat.css';
import { type Entry, type OpenLesson, progressOf, TutorBusy } from './api';
import { texts } from './i18n';
import { Tasks } from './Tasks';
import { LessonCard } from './Widgets';

const later = texts.ru.tasks.later;

const lesson: OpenLesson = {
    seq: 8,
    node: 'pprof_cpu',
    title: 'CPU-профиль из бенчмарка',
    dir: '01-pprof-cpu',
    theory: '**Как устроен CPU-профиль.**',
    task: 'В папке `01-pprof-cpu` лежит пакет `wordfreq`.',
    steps: ['Запустите бенчмарк с `-benchmem`.', 'Снимите CPU-профиль.', 'Через `list` найдите строку.'],
    path: '/home/l/workspace/01-pprof-cpu',
    done: [true, false, false],
    skipped: [false, false, false],
    step: 2,
};

afterEach(() => {
    cleanup();
});

const entry = (seq: number): Entry => ({
    seq,
    at: '2026-12-13T21:42:17Z',
    by: 'learner',
    type: 'lesson.checked',
    data: {},
});

function renderTasks(open: OpenLesson, over: Partial<Parameters<typeof Tasks>[0]> = {}) {
    const check = vi.fn(async () => entry(50));
    const skip = vi.fn(async () => entry(51));
    const stale = vi.fn();
    render(
        <div style={{ width: '420px', height: '800px', display: 'flex', flexDirection: 'column' }}>
            <Tasks
                lesson={open}
                title="CPU-профиль в pprof: top и list"
                last={40}
                closed={false}
                checking={false}
                handed={0}
                check={check}
                skip={skip}
                stale={stale}
                {...over}
            />
        </div>,
    );
    return { check, skip, stale };
}

describe('Tasks', () => {
    it('draws the task by its Markdown and the tasks up to the current one, those after it counted', () => {
        renderTasks(lesson);
        expect(screen.getByRole('heading', { level: 2, name: 'CPU-профиль в pprof: top и list' })).not.toBeNull();
        // On a lesson of steps the task stands above every task, under what the lesson is about.
        expect(screen.getByText('Об уроке').className).toBe('tasks-label');
        expect(screen.queryByText('Задача')).toBeNull();
        expect(screen.getByText('Урок · текущий узел')).not.toBeNull();
        expect(screen.getByText('01-pprof-cpu').tagName).toBe('CODE');
        const steps = within(screen.getByRole('list', { name: 'Задачи урока' })).getAllByRole('listitem');
        expect(steps.map((step) => step.className)).toEqual([
            'tasks-step tasks-step-done',
            'tasks-step tasks-step-current',
        ]);
        expect(within(steps[0] as HTMLElement).getByRole('img', { name: 'Сделана' })).not.toBeNull();
        expect(steps.map((step) => step.getAttribute('aria-current'))).toEqual([null, 'step']);
        // The third task is hidden until the second is done: only its count is drawn.
        expect(screen.queryByText(/Через/)).toBeNull();
        expect(screen.getByText('Ещё 1 задача').className).toBe('tasks-later');
        const done = getComputedStyle(within(steps[0] as HTMLElement).getByRole('img'));
        expect([done.backgroundColor, done.width, done.borderRadius]).toEqual(['rgb(242, 184, 102)', '22px', '11px']);
        const current = getComputedStyle(steps[1] as HTMLElement);
        expect([current.backgroundColor, current.borderTopColor]).toEqual(['rgb(24, 27, 32)', 'rgb(47, 53, 62)']);
        expect(screen.getByText('Задача 2 из 3')).not.toBeNull();
    });

    it('marks a task skipped, and draws the last one with none after it', () => {
        renderTasks({ ...lesson, done: [true, false, false], skipped: [false, true, false], step: 3 });
        const steps = within(screen.getByRole('list', { name: 'Задачи урока' })).getAllByRole('listitem');
        expect(steps.map((step) => step.className)).toEqual([
            'tasks-step tasks-step-done',
            'tasks-step tasks-step-skipped',
            'tasks-step tasks-step-current',
        ]);
        expect(within(steps[1] as HTMLElement).getByRole('img', { name: 'Пропущена' }).textContent).toBe('2');
        expect(getComputedStyle(steps[1]?.querySelector('.tasks-step-text') as HTMLElement).textDecorationLine).toBe(
            'line-through',
        );
        expect(screen.queryByText(/^Ещё/)).toBeNull();
        expect(screen.getByText('Задача 3 из 3')).not.toBeNull();
    });

    it('keeps its actions under the tasks, however long the current one is, and draws them as the mockup does', () => {
        const long = {
            ...lesson,
            steps: Array.from({ length: 12 }, (_, i) => `Шаг ${i + 1}: ${'слово '.repeat(300)}`),
            done: [],
            skipped: [],
            step: 1,
        };
        renderTasks(long);
        const check = screen.getByRole('button', { name: 'Проверить' });
        expect(check.getBoundingClientRect().bottom).toBeLessThanOrEqual(800);
        expect(check.getBoundingClientRect().height).toBe(44);
        expect(getComputedStyle(check).backgroundColor).toBe('rgb(242, 184, 102)');
        expect(getComputedStyle(screen.getByRole('button', { name: 'Пропустить' })).borderTopColor).toBe(
            'rgb(74, 82, 94)',
        );
        expect(screen.getByText('Задача 1 из 12')).not.toBeNull();
        expect(screen.getByText('Ещё 11 задач')).not.toBeNull();
        // The first task is the current one before any verdict.
        expect(screen.getAllByRole('listitem').map((item) => item.getAttribute('aria-current'))).toEqual(['step']);
    });

    it('draws a task of no steps', () => {
        const { steps: _steps, done: _done, skipped: _skipped, step: _step, ...plain } = lesson;
        renderTasks(plain);
        expect(screen.queryByRole('list')).toBeNull();
        expect(screen.getByText('Задача').className).toBe('tasks-label');
        expect(screen.queryByText('Об уроке')).toBeNull();
        expect(screen.queryByText(/^Задача \d+ из/)).toBeNull();
        expect(screen.getByRole('button', { name: 'Проверить' })).not.toBeNull();
    });

    it('marks no task for marks of another number of tasks', () => {
        renderTasks({ ...unstepped, done: [true, true] });
        expect(screen.queryByRole('img', { name: 'Сделана' })).toBeNull();
        expect(screen.getByText('Задача 1 из 3')).not.toBeNull();
    });

    it('hands the current task in, says that the tutor checks it, and skips it', async () => {
        const { check } = renderTasks(lesson);
        await userEvent.click(screen.getByRole('button', { name: 'Проверить' }));
        expect(check).toHaveBeenCalledTimes(1);
        // A ring turns in the button and a bar runs under the actions, the words a screen reader's (entry 39).
        expect(screen.getByRole('status').textContent).toBe('Тьютор проверяет решение…');
        expect(screen.getByRole('status').querySelector('.waiting-bar-track')).not.toBeNull();
        expect(screen.getByRole('button', { name: 'Проверить' }).querySelector('.waiting-ring')).not.toBeNull();
        expect(screen.getByRole('button', { name: 'Пропустить' }).getAttribute('aria-disabled')).toBe('true');
    });

    it('says why the check was refused, and reads the route again', async () => {
        const check = vi.fn(async (): Promise<Entry> => {
            throw new TutorBusy(409, 'busy');
        });
        const { stale } = renderTasks(lesson, { check });
        await userEvent.click(screen.getByRole('button', { name: 'Проверить' }));
        expect((await screen.findByRole('alert')).textContent).toBe(
            'Решение сейчас не сдать: тьютор ещё отвечает, урок закрыт или перешёл к другой задаче, или папку урока не прочитать.',
        );
        expect(stale).toHaveBeenCalled();
    });

    it('closes its actions while a call runs', () => {
        const { check } = renderTasks(lesson, { closed: true });
        expect(screen.getByRole('button', { name: 'Проверить' }).getAttribute('aria-disabled')).toBe('true');
        expect(check).not.toHaveBeenCalled();
    });

    it('counts the tasks after the current one, the noun in the case its number asks', () => {
        expect([later(1), later(2), later(5), later(11), later(21), later(22)]).toEqual([
            'Ещё 1 задача',
            'Ещё 2 задачи',
            'Ещё 5 задач',
            'Ещё 11 задач',
            'Ещё 21 задача',
            'Ещё 22 задачи',
        ]);
    });
});

/** The lesson with no current task from the server. */
const { step: _step, ...unstepped } = lesson;

describe('progressOf', () => {
    it('reads the current task from the server, or, with none, the first neither done nor skipped', () => {
        expect(progressOf(lesson).current).toBe(1);
        expect(progressOf({ ...unstepped, skipped: [false, true, false] }).current).toBe(2);
        expect(progressOf({ ...lesson, step: 9 }).current).toBe(2);
        const { steps: _steps, done: _done, skipped: _skipped, ...plain } = unstepped;
        expect(progressOf(plain)).toEqual({
            done: [],
            skipped: [],
            current: 0,
        });
    });
});

describe('the card of a lesson', () => {
    const card = (open: boolean, current: number | null, steps: string[] = lesson.steps ?? []) =>
        render(
            <LessonCard
                lesson={{
                    node: lesson.node,
                    title: lesson.title,
                    dir: lesson.dir,
                    theory: lesson.theory,
                    task: lesson.task,
                    steps,
                }}
                title="CPU-профиль"
                open={open}
                current={current}
                end="closed"
                last={0}
                closed={false}
                checking={false}
                handed={0}
                check={async () => entry(1)}
                skip={async () => entry(1)}
                stale={() => {}}
            />,
        );

    it('draws all the tasks of a lesson no longer open as a numbered list under the task, by their Markdown', () => {
        card(false, null);
        const steps = screen.getByRole('list', { name: 'Задачи урока' });
        expect(steps.tagName).toBe('OL');
        expect(
            within(steps)
                .getAllByRole('listitem')
                .map((step) => step.textContent),
        ).toEqual(['Запустите бенчмарк с -benchmem.', 'Снимите CPU-профиль.', 'Через list найдите строку.']);
        expect(within(steps).getAllByText('list')[0]?.tagName).toBe('CODE');
        expect(screen.getByText('Как устроен CPU-профиль.').tagName).toBe('STRONG');
        expect(screen.queryByText(/^Ещё/)).toBeNull();
    });

    it('draws the tasks of the open lesson up to its current one, those after it counted', () => {
        card(true, 0);
        expect(
            within(screen.getByRole('list', { name: 'Задачи урока' }))
                .getAllByRole('listitem')
                .map((step) => step.textContent),
        ).toEqual(['Запустите бенчмарк с -benchmem.']);
        expect(screen.getByText('Ещё 2 задачи').className).toBe('chat-lesson-later');
    });

    it('labels the task by what the lesson is about on a lesson of steps, else as the task', () => {
        card(true, 0);
        expect(screen.getByText('Об уроке').className).toBe('chat-lesson-label');
        expect(screen.queryByText('Задача')).toBeNull();
        cleanup();
        card(true, null, []);
        expect(screen.getByText('Задача').className).toBe('chat-lesson-label');
        expect(screen.queryByText('Об уроке')).toBeNull();
    });
});
