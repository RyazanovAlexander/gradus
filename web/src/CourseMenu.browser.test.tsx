// The menu of a course's actions and the dialog that deletes the course, in Chromium (DECISIONS.md,
// entry 37): the button of three dots of draft/mockup/CourseList.dc.html, its menu of one item, and
// the dialog that asks first — what is erased, that it cannot be brought back, that a tutor who
// answers is interrupted —, which deletes the course or touches nothing.
import { cleanup, render, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';

import { CourseElsewhere, CourseNotFound, ServerError } from './api';
import { CourseMenu, type DeleteCourse } from './CourseMenu';
import { inEnglish, noRussianWords } from './languages.setup';
import { markTheme } from './theme';

afterEach(() => {
    cleanup();
    markTheme('dark');
});

const id = '2026-12-08-160000-bbbb';
const name = 'Конкурентность в Go';

function renderMenu(remove: DeleteCourse = vi.fn(async () => {}), answering = false) {
    const deleted = vi.fn();
    render(
        <main>
            <p>Страница курса</p>
            <CourseMenu id={id} name={name} deleted={deleted} answering={answering} remove={remove} />
        </main>,
    );
    return { remove, deleted };
}

const menuButton = () => screen.getByRole('button', { name: `Действия с курсом «${name}»` });

async function openDialog() {
    await userEvent.click(menuButton());
    await userEvent.click(screen.getByRole('menuitem', { name: 'Удалить' }));
    return screen.getByRole('dialog', { name: 'Удалить курс?' });
}

describe('The menu of a course', () => {
    it('is the board’s button of three dots, whose menu has one item, in the colour of a deletion', async () => {
        renderMenu();
        const button = menuButton();
        const box = button.getBoundingClientRect();
        expect([box.width, box.height]).toEqual([44, 44]);
        expect(getComputedStyle(button).backgroundColor).toBe('rgb(47, 53, 62)');
        expect(getComputedStyle(button).borderTopLeftRadius).toBe('12px');
        expect(button.getAttribute('aria-expanded')).toBe('false');

        await userEvent.click(button);
        expect(button.getAttribute('aria-expanded')).toBe('true');
        const menu = screen.getByRole('menu');
        const items = within(menu).getAllByRole('menuitem');
        expect(items.map((item) => item.textContent)).toEqual(['Удалить']);
        const item = items[0] as HTMLElement;
        expect(document.activeElement).toBe(item);
        expect(getComputedStyle(item).color).toBe('rgb(255, 155, 143)');
        expect(item.getBoundingClientRect().height).toBeGreaterThanOrEqual(44);
        expect(getComputedStyle(menu).backgroundColor).toBe('rgb(35, 39, 46)');
        expect(getComputedStyle(menu).borderTopColor).toBe('rgb(58, 65, 75)');
        // Under its button, its right edge at the button's.
        const list = menu.getBoundingClientRect();
        expect(list.width).toBe(248);
        expect(list.right).toBe(box.right);
        expect(list.top).toBe(box.bottom + 2);

        markTheme('light');
        expect(getComputedStyle(item).color).toBe('rgb(200, 56, 42)');
    });

    it('closes on Escape, giving the focus back to its button, and on a press outside it', async () => {
        renderMenu();
        await userEvent.click(menuButton());
        await userEvent.keyboard('{Escape}');
        expect(screen.queryByRole('menu')).toBeNull();
        expect(document.activeElement).toBe(menuButton());

        await userEvent.click(menuButton());
        await userEvent.click(screen.getByText('Страница курса'));
        expect(screen.queryByRole('menu')).toBeNull();

        await userEvent.click(menuButton());
        await userEvent.click(menuButton());
        expect(screen.queryByRole('menu')).toBeNull();
    });
});

describe('The dialog that deletes a course', () => {
    it('says what is erased and that it cannot be brought back, the focus on the cancel', async () => {
        renderMenu();
        const dialog = await openDialog();
        expect(screen.queryByRole('menu')).toBeNull();
        expect((dialog as HTMLDialogElement).open).toBe(true);
        expect(dialog.matches(':modal')).toBe(true);
        expect(dialog.textContent).toContain(
            `Курс «${name}» будет стёрт с диска целиком: разговор с тьютором, маршрут и код уроков. Вернуть его нельзя.`,
        );
        expect(dialog.textContent).not.toContain('Тьютор сейчас отвечает');
        expect(document.activeElement).toBe(within(dialog).getByRole('button', { name: 'Отмена' }));
        expect(dialog.getAttribute('aria-describedby')).not.toBeNull();
    });

    it('draws the button that deletes filled with the colour of a deletion, in both themes', async () => {
        renderMenu();
        const dialog = await openDialog();
        const remove = within(dialog).getByRole('button', { name: 'Удалить' });
        const cancel = within(dialog).getByRole('button', { name: 'Отмена' });
        expect(getComputedStyle(remove).backgroundColor).toBe('rgb(255, 155, 143)');
        expect(getComputedStyle(remove).color).toBe('rgb(15, 17, 20)');
        expect(getComputedStyle(cancel).borderTopColor).toBe('rgb(74, 82, 94)');
        expect(getComputedStyle(dialog).backgroundColor).toBe('rgb(28, 32, 38)');
        for (const button of [remove, cancel, within(dialog).getByRole('button', { name: 'Закрыть' })]) {
            expect(button.getBoundingClientRect().height).toBeGreaterThanOrEqual(44);
        }
        markTheme('light');
        expect(getComputedStyle(remove).backgroundColor).toBe('rgb(200, 56, 42)');
        expect(getComputedStyle(remove).color).toBe('rgb(255, 255, 255)');
        expect(getComputedStyle(dialog).backgroundColor).toBe('rgb(255, 255, 255)');
    });

    it('touches nothing when cancelled, by its button, by its cross or by Escape', async () => {
        const { remove, deleted } = renderMenu();
        for (const close of [
            (dialog: HTMLElement) => userEvent.click(within(dialog).getByRole('button', { name: 'Отмена' })),
            (dialog: HTMLElement) => userEvent.click(within(dialog).getByRole('button', { name: 'Закрыть' })),
            () => userEvent.keyboard('{Escape}'),
        ]) {
            await close(await openDialog());
            expect(screen.queryByRole('dialog')).toBeNull();
            // Escape closes the dialog in the browser, which tells the page of it a moment later.
            await vi.waitFor(() => expect(document.activeElement).toBe(menuButton()));
        }
        expect(remove).not.toHaveBeenCalled();
        expect(deleted).not.toHaveBeenCalled();
    });

    it('deletes the course by its button, and says so once it is done', async () => {
        let done = () => {};
        const remove = vi.fn(() => new Promise<void>((resolve) => (done = resolve)));
        const { deleted } = renderMenu(remove);
        const dialog = await openDialog();
        expect(within(dialog).getByRole('status').textContent).toBe('');
        await userEvent.click(within(dialog).getByRole('button', { name: 'Удалить' }));
        expect(remove).toHaveBeenCalledWith(id);
        // While it runs, nothing closes the dialog or deletes it twice.
        const deleting = within(dialog).getByRole('button', { name: 'Удаляется…' }) as HTMLButtonElement;
        expect(deleting.disabled).toBe(true);
        // A ring turns where the word stood, the button as wide as before (entry 39).
        expect(deleting.querySelector('.waiting-ring')).not.toBeNull();
        // The button loses the focus, so a status of the dialog, there from the start, says it.
        expect(within(dialog).getByRole('status').textContent).toBe('Удаляется…');
        expect((within(dialog).getByRole('button', { name: 'Отмена' }) as HTMLButtonElement).disabled).toBe(true);
        // The browser would close it on the second Escape, whatever the page says to the first.
        await userEvent.keyboard('{Escape}{Escape}{Escape}');
        expect((dialog as HTMLDialogElement).open).toBe(true);
        expect(deleted).not.toHaveBeenCalled();
        done();
        await vi.waitFor(() => expect(deleted).toHaveBeenCalledOnce());
    });

    it('takes a course gone already for deleted', async () => {
        const { deleted } = renderMenu(async () => {
            throw new CourseNotFound('there is no such course');
        });
        await userEvent.click(within(await openDialog()).getByRole('button', { name: 'Удалить' }));
        await vi.waitFor(() => expect(deleted).toHaveBeenCalledOnce());
    });

    it('says that another gradus has the course, and then only that the deletion failed', async () => {
        const remove = vi
            .fn<DeleteCourse>()
            .mockRejectedValueOnce(new CourseElsewhere(409, 'elsewhere'))
            .mockRejectedValueOnce(new ServerError(500, 'disk'));
        const { deleted } = renderMenu(remove);
        const dialog = await openDialog();
        const press = () => userEvent.click(within(dialog).getByRole('button', { name: 'Удалить' }));
        await press();
        expect((await within(dialog).findByRole('alert')).textContent).toBe(
            'Этот курс занят другим запущенным gradus. Продолжите там или остановите его (Ctrl+C) и попробуйте ещё раз.',
        );
        await press();
        await vi.waitFor(() =>
            expect(within(dialog).getByRole('alert').textContent).toBe('Не удалось удалить курс. Попробуйте ещё раз.'),
        );
        expect(deleted).not.toHaveBeenCalled();
    });

    it('says when the deletion failed, and may be asked again', async () => {
        const remove = vi
            .fn<DeleteCourse>()
            .mockRejectedValueOnce(new ServerError(500, 'erase the course’s folder: permission denied'))
            .mockResolvedValueOnce(undefined);
        const { deleted } = renderMenu(remove);
        const dialog = await openDialog();
        await userEvent.click(within(dialog).getByRole('button', { name: 'Удалить' }));
        const alert = await within(dialog).findByRole('alert');
        expect(alert.textContent).toBe('Не удалось удалить курс. Попробуйте ещё раз.');
        expect(document.activeElement).toBe(within(dialog).getByRole('heading', { name: 'Удалить курс?' }));
        expect(deleted).not.toHaveBeenCalled();
        await userEvent.click(within(dialog).getByRole('button', { name: 'Удалить' }));
        await vi.waitFor(() => expect(deleted).toHaveBeenCalledOnce());
        expect(remove).toHaveBeenCalledTimes(2);
    });

    it('says that a tutor who answers is interrupted', async () => {
        renderMenu(undefined, true);
        const dialog = await openDialog();
        expect(dialog.textContent).toContain('Тьютор сейчас отвечает — ответ будет прерван.');
    });

    it('is in English on a page given in English', async () => {
        inEnglish();
        renderMenu(undefined, true);
        await userEvent.click(screen.getByRole('button', { name: `Actions with the course “${name}”` }));
        await userEvent.click(screen.getByRole('menuitem', { name: 'Delete' }));
        const dialog = screen.getByRole('dialog', { name: 'Delete the course?' });
        expect(dialog.textContent).toContain(`The course “${name}” will be erased from the disk whole`);
        expect(dialog.textContent).toContain('The tutor is answering now: the answer will be interrupted.');
        expect(within(dialog).getByRole('button', { name: 'Cancel' })).not.toBeNull();
        expect(within(dialog).getByRole('button', { name: 'Close' })).not.toBeNull();
        noRussianWords(dialog);
    });
});
