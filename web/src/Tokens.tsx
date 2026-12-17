// The tokens the open lesson took (DECISIONS.md, entry 42), in the lesson's top line beside the
// menu of its areas, as the owner chose on 2026-12-17: the number, short, and what the latest call
// added to it; under the pointer, or with the focus, what it is made of — the call that opened the
// lesson, the chat, the checks and the skips —, the tokens read from the cache, which the number
// does not count, and how many calls the provider reported no tokens of. A tap gives the focus, and
// so the tip; a tap elsewhere takes it, and the tip away. The pill acts on nothing. The server reads them from
// the journal, and the route, read again as each call ends, brings them here: the number grows with
// no reload. With no call of the lesson counted there is no number.
//
// The share of the learner's subscription, which only Claude Code reports (entry 27), is the pill's
// second part, past a thin line, by the owner's choice of the same day (entry 42, amended): a gauge
// and the share of the window nearest its limit, in the colour of an error once the subscription
// refuses calls; the tip, one for both, says under a line each window and when it resets. Either
// part stands alone: the chat's header, which has no lesson, draws the share alone (Chat.tsx).
import { useId, useState } from 'react';

import './tokens.css';
import type { Quota, LessonTokens as Tokens } from './api';
import { type Share, shareOf } from './conversation';
import { useText } from './i18n';
import { ShareIcon, TokensIcon } from './icons';

/** The tokens counted in all: the opening's, the chat's, the checks' and the skips'. */
export function totalOf(tokens: Tokens): number {
    return tokens.opening.tokens + tokens.chat.tokens + tokens.checks.tokens + tokens.skips.tokens;
}

/** How many calls of the lesson were counted. */
export function countedOf(tokens: Tokens): number {
    return tokens.opening.calls + tokens.chat.calls + tokens.checks.calls + tokens.skips.calls;
}

/** The pill of the lesson's tokens, null for none, and of the share of the subscription, null for none said. */
export function LessonTokens({ tokens, quota }: { tokens: Tokens | null; quota: Quota | null }) {
    const text = useText();
    const counted = tokens !== null && countedOf(tokens) > 0 ? tokens : null;
    const share = quota === null ? null : shareOf(quota, text.conversation);
    // A pill that goes is unmounted, and its tip with it: one that comes back opens closed, whatever
    // the pointer or the focus did while it was gone.
    return counted === null && share === null ? null : <Pill counted={counted} share={share} />;
}

function Pill({ counted, share }: { counted: Tokens | null; share: Share | null }) {
    const text = useText();
    const t = text.lesson;
    const tip = useId();
    const [shown, setShown] = useState(false);
    const exact = new Intl.NumberFormat(t.locale);
    const short = new Intl.NumberFormat(t.locale, { notation: 'compact', maximumFractionDigits: 1 });
    const total = counted === null ? 0 : totalOf(counted);
    const row = (label: string, part: { calls: number; tokens: number }) => (
        <>
            <span className="lesson-tokens-label">{label}</span>
            <span className="lesson-tokens-value">{part.calls > 0 ? exact.format(part.tokens) : '—'}</span>
        </>
    );
    const label = [counted === null ? null : t.tokens(exact.format(total)), share?.label ?? null]
        .filter((said) => said !== null)
        .join('; ');
    const out = share?.exhausted ? ' lesson-tokens-out' : '';
    return (
        // biome-ignore lint/a11y/noStaticElementInteractions: the pointer over the number shows its tip, as its focus does
        <div className="lesson-tokens" onMouseEnter={() => setShown(true)} onMouseLeave={() => setShown(false)}>
            <button
                type="button"
                className={shown ? 'lesson-tokens-count lesson-tokens-shown' : 'lesson-tokens-count'}
                aria-label={label}
                aria-describedby={tip}
                onFocus={() => setShown(true)}
                onBlur={() => setShown(false)}
                onKeyDown={(event) => event.key === 'Escape' && setShown(false)}
            >
                {counted !== null && (
                    <>
                        <TokensIcon />
                        <span>{short.format(total)}</span>
                        {countedOf(counted) > 1 && counted.last > 0 && (
                            <span className="lesson-tokens-last">{`+${short.format(counted.last)}`}</span>
                        )}
                    </>
                )}
                {counted !== null && share !== null && <span className="lesson-tokens-line" />}
                {share !== null && (
                    <span className={`lesson-tokens-share${out}`}>
                        <ShareIcon />
                        <span>{share.number}</span>
                    </span>
                )}
            </button>
            <div id={tip} role="tooltip" className="lesson-tokens-tip" hidden={!shown}>
                {counted !== null && (
                    <>
                        {row(t.tokensOpening, counted.opening)}
                        {row(t.tokensChat(counted.chat.calls), counted.chat)}
                        {row(t.tokensChecks(counted.checks.calls), counted.checks)}
                        {counted.skips.calls > 0 && row(t.tokensSkips(counted.skips.calls), counted.skips)}
                        <span className="lesson-tokens-label lesson-tokens-sum">{t.tokensTotal}</span>
                        <span className="lesson-tokens-value lesson-tokens-sum">{exact.format(total)}</span>
                        {counted.cache_read > 0 && (
                            <span className="lesson-tokens-note">
                                {t.tokensCache(exact.format(counted.cache_read))}
                            </span>
                        )}
                        {counted.unknown > 0 && (
                            <span className="lesson-tokens-note">{t.tokensUnknown(counted.unknown)}</span>
                        )}
                    </>
                )}
                {share !== null && (
                    <>
                        <span
                            className={
                                counted === null ? 'lesson-tokens-head' : 'lesson-tokens-head lesson-tokens-split'
                            }
                        >
                            {text.conversation.subscription}
                        </span>
                        {share.windows.map((w) => (
                            <span key={w.name} className="lesson-tokens-window">
                                <span className="lesson-tokens-label">{w.name}</span>
                                <span className="lesson-tokens-value">{w.share}</span>
                                {w.resets !== null && <span className="lesson-tokens-reset">{w.resets}</span>}
                            </span>
                        ))}
                        {share.exhausted && (
                            <span className="lesson-tokens-note lesson-tokens-out">{text.conversation.exhausted}</span>
                        )}
                    </>
                )}
            </div>
        </div>
    );
}
