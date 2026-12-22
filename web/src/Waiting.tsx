// The places where the learner waits for the tutor, drawn by motion rather than by a line of words
// (DECISIONS.md, entry 39, the owner's choice of 2026-12-15): each place has a look of its own —
// three dots where the tutor's words will stand, the skeleton of a lesson and of the card of a kit, a
// bar under the actions of a check, the frame of a picture — and a ring that turns inside a button. Each is a status whose
// words, the line that stood there before, are read by a screen reader and not drawn; the motion is
// hidden from it. Nothing moves when the system asks for less motion (waiting.css).
//
// A screen reader may pass over a live region that comes with its words already in it, so each
// status comes empty and takes its words once it is in the page.

import { useEffect, useState } from 'react';

import './theme.css';
import './waiting.css';

/** The words of a status, given once it is in the page, so that a screen reader reads them. */
function useAnnounced(words: string) {
    const [said, setSaid] = useState('');
    useEffect(() => setSaid(words), [words]);
    return said;
}

/** The words of a status, for a screen reader alone. */
function Said({ words }: { words: string }) {
    return <span className="visually-hidden">{useAnnounced(words)}</span>;
}

/** Three dots rising one after another: the tutor's answer in the chat, before its first words. */
export function WaitingDots({ label }: { label: string }) {
    return (
        <div role="status" className="waiting-dots">
            <span className="waiting-dots-marks" aria-hidden="true">
                <span />
                <span />
                <span />
            </span>
            <Said words={label} />
        </div>
    );
}

/** The skeleton of a lesson, a shine passing over it: a lesson being prepared. */
export function WaitingLesson({ label }: { label: string }) {
    return (
        <div role="status" className="waiting-lesson">
            <Said words={label} />
            <span className="waiting-bone waiting-bone-title" aria-hidden="true" />
            <span className="waiting-bone waiting-bone-line" aria-hidden="true" />
            <span className="waiting-bone waiting-bone-line" aria-hidden="true" />
            <span className="waiting-bone waiting-bone-line waiting-bone-short" aria-hidden="true" />
            <span className="waiting-bone waiting-bone-code" aria-hidden="true" />
        </div>
    );
}

/** The skeleton of the card of a kit, the shine passing over it: a kit the tutor reads or writes, for minutes. */
export function WaitingKit({ label }: { label: string }) {
    return (
        <div role="status" className="chat-card waiting-kit">
            <Said words={label} />
            <span className="waiting-kit-head" aria-hidden="true">
                <span className="waiting-bone waiting-kit-picture" />
                <span className="waiting-kit-names">
                    <span className="waiting-bone waiting-bone-line waiting-kit-label" />
                    <span className="waiting-bone waiting-bone-title waiting-kit-name" />
                    <span className="waiting-bone waiting-bone-line" />
                </span>
            </span>
            <span className="waiting-bone waiting-bone-line" aria-hidden="true" />
            <span className="waiting-bone waiting-bone-line waiting-bone-short" aria-hidden="true" />
            <span className="waiting-bone waiting-kit-block" aria-hidden="true" />
        </div>
    );
}

/** A thin bar with a piece running along it: a check, under the actions that hand it in. */
export function WaitingBar({ label, className }: { label: string; className?: string }) {
    return (
        <div role="status" className={className === undefined ? 'waiting-bar' : `waiting-bar ${className}`}>
            <span className="waiting-bar-track" aria-hidden="true" />
            <Said words={label} />
        </div>
    );
}

/** The frame of a picture with a sketch drawn in it: a picture the tutor is still writing. */
export function WaitingPicture({ label }: { label: string }) {
    return (
        <div role="status" className="waiting-picture">
            <Said words={label} />
            <svg aria-hidden="true" className="waiting-picture-sketch" viewBox="0 0 200 80">
                <rect x="8" y="22" width="48" height="36" rx="8" />
                <rect x="144" y="22" width="48" height="36" rx="8" />
                <path d="M56 40 H144" />
                <circle cx="100" cy="40" r="10" />
            </svg>
        </div>
    );
}

/** A quarter of a ring turning over the ring, in the colour of the text around it: inside a button. */
export function WaitingRing() {
    return (
        <svg aria-hidden="true" className="waiting-ring" width="16" height="16" viewBox="0 0 16 16">
            <circle cx="8" cy="8" r="6" className="waiting-ring-track" />
            <path d="M8 2 A6 6 0 0 1 14 8" />
        </svg>
    );
}
