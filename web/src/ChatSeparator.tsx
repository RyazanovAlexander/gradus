// The separator between the lesson's main area and the panel beside it — the tasks and the chat —,
// which sets the panel's width, by the owner's wish of 2026-12-10 for the chat, which the panel
// took over on 2026-12-13: dragged by the pointer, moved by the arrows, Home and End to
// its bounds, and a double click back to the width of the mockup, the chat's own. The width chosen
// is kept in the browser's storage; with none, the page has the mockup's. While the separator is
// dragged, the frame of the IDE takes no pointer, which would otherwise take the drag from it.
// Unseen at rest, so that the screen is the mockup's: a line under the pointer, while dragged, and
// with the keyboard's focus.
import { type RefObject, useEffect, useRef, useState } from 'react';

import { bounds, clamp, keepWidth, keyed, readWidth } from './chatWidth';
import { useText } from './i18n';
import { browserStore, type Store } from './store';

/**
 * The width of the chat in the row `row` holds, `chat` the chat: what the learner chose, held to
 * the bounds of the row as it is now, or null for the default; and what the separator needs.
 */
export function useChatWidth(
    row: RefObject<HTMLElement | null>,
    chat: RefObject<HTMLElement | null>,
    store: Store = browserStore(),
) {
    const [chosen, setChosen] = useState<number | null>(() => readWidth(store));
    // The widths of the row and of the chat as drawn, measured again whenever either changes.
    const [drawn, setDrawn] = useState({ row: 0, chat: 0 });
    const [dragging, setDragging] = useState(false);

    useEffect(() => {
        const measure = () =>
            setDrawn({
                row: row.current?.getBoundingClientRect().width ?? 0,
                chat: chat.current?.getBoundingClientRect().width ?? 0,
            });
        measure();
        const observer = new ResizeObserver(measure);
        for (const element of [row.current, chat.current]) {
            if (element) {
                observer.observe(element);
            }
        }
        return () => observer.disconnect();
    }, [row, chat]);

    const width = chosen === null || drawn.row === 0 ? null : clamp(chosen, drawn.row);
    const choose = (next: number | null, keep: boolean) => {
        setChosen(next);
        if (keep) {
            keepWidth(store, next);
        }
    };
    return { width, now: width ?? Math.round(drawn.chat), row: drawn.row, dragging, setDragging, choose };
}

export function ChatSeparator({
    row,
    state,
}: {
    row: RefObject<HTMLElement | null>;
    state: ReturnType<typeof useChatWidth>;
}) {
    const t = useText();
    const { now, row: wide, setDragging, choose } = state;
    const { min, max } = bounds(wide);
    // The width while dragged, kept once the pointer lets go.
    const dragged = useRef<number | null>(null);

    const widthAt = (x: number) => {
        const box = row.current?.getBoundingClientRect();
        return box ? clamp(box.right - x, box.width) : now;
    };

    return (
        // biome-ignore lint/a11y/useSemanticElements: a separator that is dragged and focused is no <hr>
        <div
            role="separator"
            aria-label={t.chat.panelWidth}
            aria-orientation="vertical"
            aria-valuenow={now}
            aria-valuemin={min}
            aria-valuemax={max}
            tabIndex={0}
            className="lesson-separator"
            onPointerDown={(event) => {
                if (event.button !== 0) {
                    return;
                }
                event.preventDefault();
                event.currentTarget.setPointerCapture(event.pointerId);
                dragged.current = now;
                setDragging(true);
            }}
            onPointerMove={(event) => {
                if (dragged.current === null) {
                    return;
                }
                dragged.current = widthAt(event.clientX);
                choose(dragged.current, false);
            }}
            onPointerUp={(event) => {
                if (dragged.current === null) {
                    return;
                }
                event.currentTarget.releasePointerCapture(event.pointerId);
                choose(dragged.current, true);
                dragged.current = null;
                setDragging(false);
            }}
            onPointerCancel={() => {
                if (dragged.current !== null) {
                    choose(dragged.current, true);
                }
                dragged.current = null;
                setDragging(false);
            }}
            onDoubleClick={() => choose(null, true)}
            onKeyDown={(event) => {
                const next = keyed(event.key, now, wide);
                if (next !== null) {
                    event.preventDefault();
                    choose(next, true);
                }
            }}
        />
    );
}
