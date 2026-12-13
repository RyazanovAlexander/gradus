// The field that grows with its text, in Chromium: one line empty, a line more for each line its text
// wraps into or is broken by Shift+Enter, scrolled past its max-height, fitted anew to a new width;
// Enter sends its form, and breaks no line.
import { cleanup, render, screen } from '@testing-library/react';
import { useRef, useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';
import { GrowingField } from './GrowingField';

afterEach(() => {
    cleanup();
});

// A line of 20 px and 10 px over and under it, as the stylesheets draw theirs, in a form whose sending
// is caught.
function Form({ sent, width = 300, start = '' }: { sent: (text: string) => void; width?: number; start?: string }) {
    const ref = useRef<HTMLTextAreaElement>(null);
    const [text, setText] = useState(start);
    return (
        <form
            onSubmit={(event) => {
                event.preventDefault();
                sent(text);
            }}
        >
            <GrowingField
                ref={ref}
                aria-label="Поле"
                value={text}
                onChange={(event) => setText(event.target.value)}
                style={{
                    width,
                    boxSizing: 'border-box',
                    padding: '10px 0',
                    border: 0,
                    font: '16px/20px sans-serif',
                    maxHeight: 100,
                    overflowY: 'auto',
                    resize: 'none',
                }}
            />
        </form>
    );
}

// The field alone, saying when its height changed.
function Told({ resized }: { resized: () => void }) {
    const ref = useRef<HTMLTextAreaElement>(null);
    const [text, setText] = useState('');
    return (
        <GrowingField
            ref={ref}
            aria-label="Поле"
            value={text}
            onResized={resized}
            onChange={(event) => setText(event.target.value)}
            style={{ width: 300, padding: 0, border: 0, font: '16px/20px sans-serif', resize: 'none' }}
        />
    );
}

const field = () => screen.getByRole<HTMLTextAreaElement>('textbox', { name: 'Поле' });
const height = () => field().getBoundingClientRect().height;

describe('GrowingField', () => {
    it('is one line high while it is empty', () => {
        render(<Form sent={vi.fn()} />);
        expect(field().rows).toBe(1);
        expect(height()).toBe(40);
    });

    it('grows a line for each line Shift+Enter breaks, and sends nothing', async () => {
        const sent = vi.fn();
        render(<Form sent={sent} />);
        await userEvent.type(field(), 'один{Shift>}{Enter}{/Shift}два{Shift>}{Enter}{/Shift}три');
        expect(field().value).toBe('один\nдва\nтри');
        expect(height()).toBe(80);
        expect(sent).not.toHaveBeenCalled();
    });

    it('sends its form by Enter, and breaks no line', async () => {
        const sent = vi.fn();
        render(<Form sent={sent} />);
        await userEvent.type(field(), 'Когда?{Enter}');
        expect(sent).toHaveBeenCalledWith('Когда?');
        expect(field().value).toBe('Когда?');
        expect(height()).toBe(40);
    });

    it('sends nothing by the Enter that confirms the word of an input method, Safari’s too', () => {
        const sent = vi.fn();
        render(<Form sent={sent} />);
        const composing = new KeyboardEvent('keydown', {
            key: 'Enter',
            bubbles: true,
            cancelable: true,
            isComposing: true,
        });
        // Safari's: the composition already ended, the key code still that of one.
        const safari = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true, keyCode: 229 });
        expect(safari.keyCode).toBe(229);
        for (const enter of [composing, safari]) {
            field().dispatchEvent(enter);
            expect(enter.defaultPrevented).toBe(false);
        }
        expect(sent).not.toHaveBeenCalled();
    });

    it('says when its height changed, and only then', async () => {
        const resized = vi.fn();
        render(<Told resized={resized} />);
        resized.mockClear();
        await userEvent.type(field(), 'один');
        expect(resized).not.toHaveBeenCalled();
        await userEvent.type(field(), '{Shift>}{Enter}{/Shift}');
        expect(resized).toHaveBeenCalledTimes(1);
    });

    it('moves nothing around it while it is measured: a box over it scrolled to its end stays there', async () => {
        // As beside the lesson: a column of a fixed height, the conversation scrolled in its own box
        // over the field, which takes the rest.
        render(
            <div style={{ height: 400, display: 'flex', flexDirection: 'column' }}>
                <div data-testid="box" style={{ flex: '1 1 0', minHeight: 0, overflowY: 'auto' }}>
                    <div style={{ height: 3000 }} />
                </div>
                <Form sent={vi.fn()} start={'строка\n'.repeat(3)} />
            </div>,
        );
        const box = screen.getByTestId('box');
        box.scrollTo({ top: box.scrollHeight });
        const end = box.scrollTop;
        expect(end).toBeGreaterThan(0);
        await userEvent.type(field(), 'x');
        expect(box.scrollTop).toBe(end);
        expect((field().form as HTMLFormElement).style.minHeight).toBe('');
    });

    it('grows with a text that wraps, and shrinks back when it is taken away', async () => {
        render(<Form sent={vi.fn()} />);
        await userEvent.type(field(), 'слово '.repeat(12));
        expect(height()).toBeGreaterThan(40);
        await userEvent.clear(field());
        expect(height()).toBe(40);
    });

    it('stops at its max-height and scrolls past it', async () => {
        render(<Form sent={vi.fn()} start={'строка\n'.repeat(10)} />);
        expect(height()).toBe(100);
        expect(field().scrollHeight).toBeGreaterThan(100);
    });

    it('fits itself anew to a new width', async () => {
        const { rerender } = render(<Form sent={vi.fn()} width={600} start={'слово '.repeat(6)} />);
        expect(height()).toBe(40);
        rerender(<Form sent={vi.fn()} width={150} start={'слово '.repeat(6)} />);
        await vi.waitFor(() => expect(height()).toBeGreaterThan(40));
    });
});
