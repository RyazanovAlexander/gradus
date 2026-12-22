// The dialog that deletes a kit of the learner's own, in Chromium (DECISIONS.md, entry 45): what it says of
// what goes with the kit and of the courses on it, which it asks as it opens; that nothing is deleted before
// that is known; the deletion, asked once; what may be left in Docker; and where the focus goes. The look is
// that of draft/mockup/KitDeletion.dc.html, which the comparison by snapshots, tools/screens/, holds. The
// server is the test's own.
import { act, cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';

import { type KitDeletion, KitNotFound, ServerError } from './api';
import { KitDeletionDialog, type KitDeletionServer, KitMenu } from './KitDeletion';
import { inEnglish, noRussianWords } from './languages.setup';
import { markTheme } from './theme';

beforeEach(async () => {
    await page.viewport(1200, 1000);
});

afterEach(cleanup);

const nothing: KitDeletion = { courses: [], docker: true, building: false, kept: false };
const courses = (n: number) => Array.from({ length: n }, (_, i) => ({ id: `c${i}`, name: `Курс ${i + 1}` }));
const left = { images: ['gradus-course:1000-1000-own-haskell-*'], volume: 'gradus-cache-1000-own-haskell' };

/** The dialog of the kit, over a server that answers `goes`, unless the test gives its own. */
async function opened({
    goes = nothing,
    id = 'own-haskell',
    name = 'Haskell',
    ...over
}: { goes?: KitDeletion; id?: string; name?: string } & Partial<KitDeletionServer> = {}) {
    const server = {
        read: vi.fn<KitDeletionServer['read']>(async () => goes),
        remove: vi.fn<KitDeletionServer['remove']>(async () => null),
        ...over,
    };
    const closed = vi.fn();
    const deleted = vi.fn();
    render(<KitDeletionDialog id={id} name={name} server={server} closed={closed} deleted={deleted} />);
    await act(async () => {});
    return { server, closed, deleted };
}

const dialog = () => screen.getByRole<HTMLDialogElement>('dialog');
const button = (name: string) => within(dialog()).getByRole<HTMLButtonElement>('button', { name });
/** The lines of the dialog, and the items of its list, in order. */
const lines = () => [...dialog().querySelectorAll('.course-dialog-text :is(p, li, pre)')].map((e) => e.textContent);
const press = (name: string) => act(async () => button(name).click());

const whole =
    'Набор «Haskell» будет стёрт целиком: папка kits/haskell со всеми файлами, а в Docker — образ и кэш. Вернуть его нельзя.';
const stay =
    'Сами курсы останутся: разговоры, маршруты и код уроков целы. Но IDE в них закроется, а тьютор не сможет запускать команды, пока вы не согласуете с ним в чате цель с другим набором.';

describe('The dialog that deletes a kit, before it does', () => {
    it('says what goes with a kit no course is on, the focus on the safer action', async () => {
        const { server } = await opened();
        expect(server.read).toHaveBeenCalledExactlyOnceWith('own-haskell');
        expect(dialog().matches(':modal')).toBe(true);
        expect(screen.getByRole('dialog', { name: 'Удалить набор?' })).toBe(dialog());
        expect(lines()).toEqual([whole]);
        expect(dialog().querySelector('code')?.textContent ?? '').toBe('kits/haskell');
        expect(document.activeElement).toBe(button('Отмена'));
    });

    it('says nothing of Docker where it holds nothing of the kit', async () => {
        await opened({ goes: { ...nothing, docker: false } });
        expect(lines()).toEqual([
            'Набор «Haskell» будет стёрт целиком: папка kits/haskell со всеми файлами. Вернуть его нельзя.',
        ]);
    });

    it('says what else goes with it, and that the build of its image is interrupted', async () => {
        await opened({ goes: { ...nothing, building: true, kept: true } });
        expect(lines()).toEqual([
            whole,
            'Вместе с ним уйдут файлы, которые gradus сохранил в kits/.kept/haskell: вы их не подтверждали.',
            'Сейчас собирается его образ, сборка будет прервана.',
        ]);
    });

    it.each([
        [1, []],
        [5, []],
        [6, ['и ещё 1 курс']],
        [7, ['и ещё 2 курса']],
        [10, ['и ещё 5 курсов']],
        [16, ['и ещё 11 курсов']],
        [26, ['и ещё 21 курс']],
    ])('names the courses on it, no more than five, of %i', async (n, more) => {
        await opened({ goes: { ...nothing, courses: courses(n) } });
        const named = courses(Math.min(n, 5)).map((course) => course.name);
        expect(lines()).toEqual([whole, 'На нём идут курсы:', ...named, ...more, stay]);
    });

    it('draws every name as text alone, whatever is in it, and none leaves the dialog', async () => {
        const hostile = '<img src=x onerror="window.hacked = true"> {} **b** $&';
        const long = 'Ж'.repeat(300);
        await opened({
            id: 'own-a\\b {}<b>',
            name: hostile,
            goes: {
                ...nothing,
                kept: true,
                courses: [
                    { id: 'a', name: hostile },
                    { id: 'b', name: long },
                ],
            },
        });
        const said = lines();
        expect(said[0]).toBe(
            `Набор «${hostile}» будет стёрт целиком: папка kits/a\\b {}<b> со всеми файлами, а в Docker — образ и кэш. Вернуть его нельзя.`,
        );
        expect(said[1]).toContain('kits/.kept/a\\b {}<b>:');
        expect(said.slice(3, 5)).toEqual([hostile, long]);
        expect(dialog().querySelector('img, b, strong')).toBeNull();
        expect(window).not.toHaveProperty('hacked');
        expect(dialog().scrollWidth).toBe(dialog().clientWidth);
    });

    it('is read whole in a low and narrow window, its actions too', async () => {
        await page.viewport(360, 420);
        await opened({ goes: { courses: courses(9), docker: true, building: true, kept: true } });
        const box = dialog().getBoundingClientRect();
        expect(box.top).toBeGreaterThanOrEqual(0);
        expect(box.bottom).toBeLessThanOrEqual(420);
        expect(box.right).toBeLessThanOrEqual(360);
        expect(dialog().scrollWidth).toBe(dialog().clientWidth);
        button('Удалить').scrollIntoView();
        const last = button('Удалить').getBoundingClientRect();
        expect(last.bottom).toBeLessThanOrEqual(box.bottom);
    });

    it('deletes nothing before it is known what goes with the kit', async () => {
        let answer: (goes: KitDeletion) => void = () => {};
        const { server } = await opened({ read: () => new Promise((resolve) => (answer = resolve)) });
        expect(lines()).toEqual([]);
        expect(dialog().querySelectorAll('.waiting-bone')).toHaveLength(2);
        expect(button('Удалить').disabled).toBe(true);
        await press('Удалить');
        expect(server.remove).not.toHaveBeenCalled();
        expect(document.activeElement).toBe(button('Отмена'));
        await act(async () => answer(nothing));
        expect(dialog().querySelectorAll('.waiting-bone')).toHaveLength(0);
        expect(button('Удалить').disabled).toBe(false);
        expect(document.activeElement).toBe(button('Отмена'));
    });

    it('says that it could not learn that, deletes nothing, and asks again by the learner’s action', async () => {
        const read = vi
            .fn<KitDeletionServer['read']>()
            .mockRejectedValueOnce(new ServerError(500, 'read the folder of courses: permission denied'))
            .mockResolvedValueOnce(nothing);
        const { server, deleted } = await opened({ read });
        expect(within(dialog()).getByRole('alert').textContent).toBe(
            'Не удалось узнать, что уйдёт вместе с набором. Попробуйте ещё раз.',
        );
        expect(within(dialog()).queryByRole('button', { name: 'Удалить' })).toBeNull();
        await press('Попробовать ещё раз');
        expect(read).toHaveBeenCalledTimes(2);
        expect(within(dialog()).queryByRole('alert')).toBeNull();
        expect(lines()).toEqual([whole]);
        expect(button('Удалить').disabled).toBe(false);
        expect(server.remove).not.toHaveBeenCalled();
        expect(deleted).not.toHaveBeenCalled();
    });

    it('takes the second press of a double one, or Enter held, on the action that asks again for no deletion', async () => {
        for (const again of [
            () => userEvent.dblClick(button('Попробовать ещё раз')),
            async () => {
                button('Попробовать ещё раз').focus();
                await userEvent.keyboard('{Enter}');
                // Where the focus is by the time the key repeats.
                expect(document.activeElement).toBe(button('Отмена'));
            },
        ]) {
            const read = vi
                .fn<KitDeletionServer['read']>()
                .mockRejectedValueOnce(new ServerError(500, 'permission denied'))
                .mockResolvedValue(nothing);
            const { server } = await opened({ read });
            await again();
            await vi.waitFor(() => expect(button('Удалить').disabled).toBe(false));
            expect(read).toHaveBeenCalledTimes(2);
            expect(server.remove).not.toHaveBeenCalled();
            cleanup();
        }
    });

    it('takes a kit that is gone already for deleted, as it opens', async () => {
        const { deleted, closed } = await opened({ read: () => Promise.reject(new KitNotFound('no such kit')) });
        expect(deleted).toHaveBeenCalledOnce();
        expect(closed).not.toHaveBeenCalled();
    });

    it.each(['Отмена', 'Закрыть', '{Escape}'])('is left by %s with nothing deleted', async (way) => {
        const { server, closed, deleted } = await opened();
        await (way === '{Escape}' ? userEvent.keyboard(way) : userEvent.click(button(way)));
        await vi.waitFor(() => expect(closed).toHaveBeenCalledOnce());
        expect(server.remove).not.toHaveBeenCalled();
        expect(deleted).not.toHaveBeenCalled();
    });
});

describe('The dialog that deletes a kit, as it does', () => {
    it('asks once, says that it runs, and nothing closes it until the answer', async () => {
        let done: (value: null) => void = () => {};
        const remove = vi.fn<KitDeletionServer['remove']>(() => new Promise((resolve) => (done = resolve)));
        const { closed, deleted } = await opened({ remove });
        await userEvent.dblClick(button('Удалить'));
        expect(remove).toHaveBeenCalledExactlyOnceWith('own-haskell');
        expect(button('Удаляем…').disabled).toBe(true);
        expect(button('Удаляем…').querySelector('.waiting-ring')).not.toBeNull();
        expect(within(dialog()).getByRole('status').textContent).toBe('Удаляем…');
        // The browser would close a dialog on the second Escape, whatever the page says to the first.
        await userEvent.keyboard('{Escape}{Escape}{Escape}');
        expect(dialog().open).toBe(true);
        expect(closed).not.toHaveBeenCalled();
        expect(deleted).not.toHaveBeenCalled();
        await act(async () => done(null));
        expect(deleted).toHaveBeenCalledOnce();
    });

    it('takes a kit that is gone by then for deleted', async () => {
        const { deleted } = await opened({ remove: () => Promise.reject(new KitNotFound('no such kit')) });
        await press('Удалить');
        expect(deleted).toHaveBeenCalledOnce();
    });

    it('says that it could not, and may be asked again', async () => {
        const remove = vi
            .fn<KitDeletionServer['remove']>()
            .mockRejectedValueOnce(new ServerError(500, 'permission denied'))
            .mockResolvedValueOnce(null);
        const { deleted } = await opened({ remove });
        await press('Удалить');
        expect(within(dialog()).getByRole('alert').textContent).toBe('Не удалось удалить набор. Попробуйте ещё раз.');
        expect(lines()).toEqual([whole]);
        // The buttons were closed as it ran: the focus is in the dialog still.
        expect(document.activeElement).toBe(within(dialog()).getByRole('heading'));
        expect(deleted).not.toHaveBeenCalled();
        await press('Удалить');
        expect(deleted).toHaveBeenCalledOnce();
    });

    it('says what may be left where Docker did not answer, and tells the page once it is closed', async () => {
        const { closed, deleted } = await opened({ remove: async () => ({ ...left, silent: true }) });
        await press('Удалить');
        expect(screen.getByRole('dialog', { name: 'Набор удалён' })).toBe(dialog());
        expect(lines()).toEqual([
            'Папка набора стёрта. Но Docker не ответил, поэтому в нём могли остаться образ и кэш набора:',
            `${left.images[0]}\n${left.volume}`,
            'gradus уберёт их сам при следующем запуске, если Docker ответит.',
        ]);
        expect(document.activeElement).toBe(within(dialog()).getByRole('heading', { name: 'Набор удалён' }));
        expect(deleted).not.toHaveBeenCalled();
        await userEvent.keyboard('{Escape}');
        await vi.waitFor(() => expect(deleted).toHaveBeenCalledOnce());
        expect(closed).not.toHaveBeenCalled();
    });

    it('asks again for what Docker refused to remove, and says when that failed', async () => {
        const image = 'gradus-course:1000-1000-own-haskell-ab';
        const remove = vi
            .fn<KitDeletionServer['remove']>()
            .mockResolvedValueOnce({ images: [image], silent: false })
            .mockRejectedValueOnce(new ServerError(500, 'permission denied'))
            .mockResolvedValueOnce(null);
        const { deleted } = await opened({ remove });
        await press('Удалить');
        const said = [
            'Папка набора стёрта. Но Docker убрал не всё, в нём осталось:',
            image,
            'gradus попробует ещё раз при следующем запуске.',
        ];
        expect(lines()).toEqual(said);
        await press('Попробовать ещё раз');
        expect(within(dialog()).getByRole('alert').textContent).toBe(
            'Не удалось убрать остальное. Попробуйте ещё раз.',
        );
        expect(lines()).toEqual(said);
        await press('Попробовать ещё раз');
        expect(remove).toHaveBeenCalledTimes(3);
        expect(deleted).toHaveBeenCalledOnce();
    });

    it('is in English, in the light theme too', async () => {
        inEnglish();
        markTheme('light');
        await opened({
            goes: { courses: courses(6), docker: true, building: true, kept: true },
            remove: async () => ({ ...left, silent: true }),
        });
        expect(lines()).toContain('and 1 more course');
        expect(getComputedStyle(dialog()).backgroundColor).toBe('rgb(255, 255, 255)');
        noRussianWords(dialog());
        await press('Delete');
        expect(screen.getByRole('dialog', { name: 'The kit is deleted' })).toBe(dialog());
        noRussianWords(dialog());
    });
});

describe('The menu of a kit', () => {
    it('opens the dialog by its item, and does nothing while that is closed', async () => {
        const onDelete = vi.fn();
        const { rerender } = render(<KitMenu name="Haskell" muted onDelete={onDelete} />);
        const more = screen.getByRole('button', { name: 'Действия с набором «Haskell»' });
        await userEvent.click(more);
        const item = () => screen.getByRole('menuitem', { name: 'Удалить' });
        expect(item().getAttribute('aria-disabled')).toBe('true');
        act(() => item().click());
        expect(onDelete).not.toHaveBeenCalled();
        rerender(<KitMenu name="Haskell" onDelete={onDelete} />);
        expect(item().getAttribute('aria-disabled')).toBeNull();
        await userEvent.click(item());
        expect(onDelete).toHaveBeenCalledExactlyOnceWith(more);
        expect(screen.queryByRole('menu')).toBeNull();
    });
});
