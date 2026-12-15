// The tasks of the lesson's screen (Tasks.tsx) and the steps of the card of a lesson in the chat, in
// Chromium: the task drawn by its Markdown, the steps marked as the verdict says, the current one,
// the count, and the actions that hand the solution in and skip the lesson.
import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';

import './frame.css';
import './lesson.css';
import './chat.css';
import { type Entry, type OpenLesson, TutorBusy } from './api';
import { texts } from './i18n';
import { Tasks } from './Tasks';
import { LessonCard } from './Widgets';

const stepsDone = texts.ru.tasks.stepsDone;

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
    it('draws the task by its Markdown and its steps, marked as the last verdict says, the first not done current', () => {
        renderTasks(lesson);
        expect(screen.getByRole('heading', { level: 2, name: 'CPU-профиль в pprof: top и list' })).not.toBeNull();
        expect(screen.getByText('Урок · текущий узел')).not.toBeNull();
        expect(screen.getByText('01-pprof-cpu').tagName).toBe('CODE');
        const steps = within(screen.getByRole('list', { name: 'Шаги задачи' })).getAllByRole('listitem');
        expect(steps.map((step) => step.className)).toEqual([
            'tasks-step tasks-step-done',
            'tasks-step tasks-step-current',
            'tasks-step',
        ]);
        expect(within(steps[0] as HTMLElement).getByRole('img', { name: 'Сделан' })).not.toBeNull();
        expect(steps.map((step) => step.getAttribute('aria-current'))).toEqual([null, 'step', null]);
        expect(steps[2]?.textContent).toBe('3Через list найдите строку.');
        const done = getComputedStyle(within(steps[0] as HTMLElement).getByRole('img'));
        expect([done.backgroundColor, done.width, done.borderRadius]).toEqual(['rgb(242, 184, 102)', '22px', '11px']);
        const current = getComputedStyle(steps[1] as HTMLElement);
        expect([current.backgroundColor, current.borderTopColor]).toEqual(['rgb(24, 27, 32)', 'rgb(47, 53, 62)']);
        expect(screen.getByText('1 из 3 шагов')).not.toBeNull();
    });

    it('keeps its actions under the steps, however many there are, and draws them as the mockup does', () => {
        const long = {
            ...lesson,
            steps: Array.from({ length: 12 }, (_, i) => `Шаг ${i + 1}: ${'слово '.repeat(30)}`),
            done: [],
        };
        renderTasks(long);
        const check = screen.getByRole('button', { name: 'Проверить' });
        expect(check.getBoundingClientRect().bottom).toBeLessThanOrEqual(800);
        expect(check.getBoundingClientRect().height).toBe(44);
        expect(getComputedStyle(check).backgroundColor).toBe('rgb(242, 184, 102)');
        expect(getComputedStyle(screen.getByRole('button', { name: 'Пропустить' })).borderTopColor).toBe(
            'rgb(74, 82, 94)',
        );
        expect(screen.getByText('0 из 12 шагов')).not.toBeNull();
        // The first step is the current one before any verdict marks them.
        expect(screen.getAllByRole('listitem')[0]?.getAttribute('aria-current')).toBe('step');
    });

    it('draws a task of no steps, and marks of another number as none', () => {
        const { steps: _steps, done: _done, ...plain } = lesson;
        renderTasks(plain);
        expect(screen.queryByRole('list')).toBeNull();
        expect(screen.queryByText(/из \d+ шаг/)).toBeNull();
        expect(screen.getByRole('button', { name: 'Проверить' })).not.toBeNull();
    });

    it('marks no step for marks of another number of steps', () => {
        renderTasks({ ...lesson, done: [true, true] });
        expect(screen.queryByRole('img', { name: 'Сделан' })).toBeNull();
        expect(screen.getByText('0 из 3 шагов')).not.toBeNull();
    });

    it('hands the solution in, says that the tutor checks it, and skips the lesson', async () => {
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
            'Решение сейчас не сдать: тьютор ещё отвечает, урок закрыт или папку урока не прочитать.',
        );
        expect(stale).toHaveBeenCalled();
    });

    it('closes its actions while a call runs', () => {
        const { check } = renderTasks(lesson, { closed: true });
        expect(screen.getByRole('button', { name: 'Проверить' }).getAttribute('aria-disabled')).toBe('true');
        expect(check).not.toHaveBeenCalled();
    });

    it('says how many steps are done, the noun in the case its number asks', () => {
        expect([stepsDone(0, 1), stepsDone(1, 3), stepsDone(2, 11), stepsDone(5, 21), stepsDone(0, 12)]).toEqual([
            '0 из 1 шага',
            '1 из 3 шагов',
            '2 из 11 шагов',
            '5 из 21 шага',
            '0 из 12 шагов',
        ]);
    });
});

describe('the card of a lesson', () => {
    it('draws the steps of the task as a numbered list under the task, by their Markdown', () => {
        render(
            <LessonCard
                lesson={{
                    node: lesson.node,
                    title: lesson.title,
                    dir: lesson.dir,
                    theory: lesson.theory,
                    task: lesson.task,
                    steps: lesson.steps ?? [],
                }}
                title="CPU-профиль"
                open={false}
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
        const steps = screen.getByRole('list', { name: 'Шаги задачи' });
        expect(steps.tagName).toBe('OL');
        expect(
            within(steps)
                .getAllByRole('listitem')
                .map((step) => step.textContent),
        ).toEqual(['Запустите бенчмарк с -benchmem.', 'Снимите CPU-профиль.', 'Через list найдите строку.']);
        expect(within(steps).getAllByText('list')[0]?.tagName).toBe('CODE');
        expect(screen.getByText('Как устроен CPU-профиль.').tagName).toBe('STRONG');
    });
});
