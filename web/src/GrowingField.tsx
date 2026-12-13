// The field of text of the start screen and of the chat, by the owner's decision of 2026-12-13: a
// textarea of one line that grows downwards with its text, line by line, as a long text wraps or a
// line is broken, up to the max-height of its stylesheet, past which it scrolls. Enter sends its
// form, as the field of one line did; Shift+Enter breaks the line. An Enter that ends the
// composition of an input method only confirms its word: Safari ends the composition before the
// key's event, which then says no composition runs but keeps the key code of one, 229.
import {
    type KeyboardEvent,
    type RefObject,
    type TextareaHTMLAttributes,
    useCallback,
    useLayoutEffect,
    useRef,
} from 'react';

type Props = Omit<TextareaHTMLAttributes<HTMLTextAreaElement>, 'rows' | 'onKeyDown' | 'value'> & {
    ref: RefObject<HTMLTextAreaElement | null>;
    value: string;
    /** Called once the field's height has changed, after it is set: the chat keeps its end in sight. */
    onResized?: () => void;
};

export function GrowingField({ ref, value, onResized, ...props }: Props) {
    const resized = useRef(onResized);
    useLayoutEffect(() => {
        resized.current = onResized;
    });
    // The height of its text, measured with no height of its own; the stylesheet's max-height bounds
    // it. While it is measured, its parent keeps its height, so that nothing around the field moves
    // and no scrolled box is cut short for that moment.
    const fitHeight = useCallback(() => {
        const area = ref.current;
        if (area === null) {
            return;
        }
        const before = area.style.height;
        const parent = area.parentElement;
        const kept = parent?.style.minHeight ?? '';
        if (parent !== null) {
            parent.style.minHeight = `${parent.offsetHeight}px`;
        }
        area.style.height = 'auto';
        area.style.height = `${area.scrollHeight}px`;
        if (parent !== null) {
            parent.style.minHeight = kept;
        }
        if (area.style.height !== before) {
            resized.current?.();
        }
    }, [ref]);
    // Fitted to each value before it is painted.
    useLayoutEffect(() => {
        if (ref.current?.value === value) {
            fitHeight();
        }
    }, [ref, value, fitHeight]);
    // And to each width: the window, or the chat beside the lesson, made narrower wraps the text anew.
    // It is fitted in the next frame, not in the observer's callback, whose change of the height
    // the observer would have to report in the same frame.
    useLayoutEffect(() => {
        const area = ref.current;
        if (area === null) {
            return;
        }
        let width = area.clientWidth;
        let frame = 0;
        const observer = new ResizeObserver(() => {
            if (area.clientWidth !== width) {
                width = area.clientWidth;
                cancelAnimationFrame(frame);
                frame = requestAnimationFrame(fitHeight);
            }
        });
        observer.observe(area);
        return () => {
            observer.disconnect();
            cancelAnimationFrame(frame);
        };
    }, [ref, fitHeight]);
    const keyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
        const composing = event.nativeEvent.isComposing || event.nativeEvent.keyCode === 229;
        if (event.key === 'Enter' && !event.shiftKey && !composing) {
            event.preventDefault();
            event.currentTarget.form?.requestSubmit();
        }
    };
    return <textarea ref={ref} rows={1} value={value} onKeyDown={keyDown} {...props} />;
}
