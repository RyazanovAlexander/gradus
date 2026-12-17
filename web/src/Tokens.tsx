// The tokens the open lesson took (DECISIONS.md, entry 42), in the lesson's top line beside the
// menu of its areas, as the owner chose on 2026-12-17: the number, short, and what the latest call
// added to it; under the pointer, or with the focus, what it is made of — the call that opened the
// lesson, the chat, the checks and the skips —, the tokens read from the cache, which the number
// does not count, and how many calls the provider reported no tokens of. A tap gives the focus, and
// so the tip; a tap elsewhere takes it, and the tip away. The pill acts on nothing. The server reads them from
// the journal, and the route, read again as each call ends, brings them here: the number grows with
// no reload. With no call of the lesson counted there is no number.
import { useId, useState } from 'react';

import type { LessonTokens as Tokens } from './api';
import { useText } from './i18n';
import { TokensIcon } from './icons';

/** The tokens counted in all: the opening's, the chat's, the checks' and the skips'. */
export function totalOf(tokens: Tokens): number {
    return tokens.opening.tokens + tokens.chat.tokens + tokens.checks.tokens + tokens.skips.tokens;
}

/** How many calls of the lesson were counted. */
export function countedOf(tokens: Tokens): number {
    return tokens.opening.calls + tokens.chat.calls + tokens.checks.calls + tokens.skips.calls;
}

export function LessonTokens({ tokens }: { tokens: Tokens }) {
    const t = useText().lesson;
    const tip = useId();
    const [shown, setShown] = useState(false);
    const calls = countedOf(tokens);
    if (calls === 0) {
        return null;
    }
    const exact = new Intl.NumberFormat(t.locale);
    const short = new Intl.NumberFormat(t.locale, { notation: 'compact', maximumFractionDigits: 1 });
    const total = totalOf(tokens);
    const row = (label: string, part: { calls: number; tokens: number }) => (
        <>
            <span className="lesson-tokens-label">{label}</span>
            <span className="lesson-tokens-value">{part.calls > 0 ? exact.format(part.tokens) : '—'}</span>
        </>
    );
    return (
        // biome-ignore lint/a11y/noStaticElementInteractions: the pointer over the number shows its tip, as its focus does
        <div className="lesson-tokens" onMouseEnter={() => setShown(true)} onMouseLeave={() => setShown(false)}>
            <button
                type="button"
                className={shown ? 'lesson-tokens-count lesson-tokens-shown' : 'lesson-tokens-count'}
                aria-label={t.tokens(exact.format(total))}
                aria-describedby={tip}
                onFocus={() => setShown(true)}
                onBlur={() => setShown(false)}
                onKeyDown={(event) => event.key === 'Escape' && setShown(false)}
            >
                <TokensIcon />
                <span>{short.format(total)}</span>
                {calls > 1 && tokens.last > 0 && (
                    <span className="lesson-tokens-last">{`+${short.format(tokens.last)}`}</span>
                )}
            </button>
            <div id={tip} role="tooltip" className="lesson-tokens-tip" hidden={!shown}>
                {row(t.tokensOpening, tokens.opening)}
                {row(t.tokensChat(tokens.chat.calls), tokens.chat)}
                {row(t.tokensChecks(tokens.checks.calls), tokens.checks)}
                {tokens.skips.calls > 0 && row(t.tokensSkips(tokens.skips.calls), tokens.skips)}
                <span className="lesson-tokens-label lesson-tokens-sum">{t.tokensTotal}</span>
                <span className="lesson-tokens-value lesson-tokens-sum">{exact.format(total)}</span>
                {tokens.cache_read > 0 && (
                    <span className="lesson-tokens-note">{t.tokensCache(exact.format(tokens.cache_read))}</span>
                )}
                {tokens.unknown > 0 && <span className="lesson-tokens-note">{t.tokensUnknown(tokens.unknown)}</span>}
            </div>
        </div>
    );
}
