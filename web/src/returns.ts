// When a page asks its server again with no timer: the learner is back at it — its tab shown again, its
// window in front, or the page brought back from the browser's cache —, since what it shows may have been
// changed outside gradus meanwhile, as the folder of a kit of the learner's own is.
import { useEffect, useRef } from 'react';

/** One return may be told by several events: those within this time, in ms, are one. */
const TOGETHER = 50;

/** Calls back each time the learner comes back to the page, but for the page's opening. */
export function useReturns(back: () => void) {
    const called = useRef(back);
    useEffect(() => {
        called.current = back;
    }, [back]);
    useEffect(() => {
        let due: ReturnType<typeof setTimeout> | undefined;
        const returned = () => {
            due ??= setTimeout(() => {
                due = undefined;
                called.current();
            }, TOGETHER);
        };
        const shown = () => {
            if (document.visibilityState === 'visible') {
                returned();
            }
        };
        const restored = (event: PageTransitionEvent) => {
            if (event.persisted) {
                returned();
            }
        };
        document.addEventListener('visibilitychange', shown);
        window.addEventListener('focus', shown);
        window.addEventListener('pageshow', restored);
        return () => {
            clearTimeout(due);
            document.removeEventListener('visibilitychange', shown);
            window.removeEventListener('focus', shown);
            window.removeEventListener('pageshow', restored);
        };
    }, []);
}
