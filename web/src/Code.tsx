// The code of the tutor's text, as DECISIONS.md, entry 24, decided on 2026-12-14: a block of code in
// the language it names drawn by its tokens (highlight.ts), a <span> of each token's class, in the
// colours of the lesson's IDE (markdown.css) — drawn as it is until the languages are loaded, and
// kept so if they cannot be —; code within a line as it is. A block holds the action
// that copies it, an icon in its top right corner, seen while the pointer is over the block or the
// action has the focus: it copies the block's text, and says so for two seconds by a tick; when the
// clipboard refuses, it selects the text instead, and says to copy it by the keys of the learner's
// system. A block gone — a message the model finished is drawn anew — says nothing more.
//
// Code within a line whose text names a path of the lesson is a link on the lesson's page, as
// decided on 2026-12-14 (entry 35, the paths of the lesson's files): the page gives the text the
// paths it may show (PathLinks), and the code that names one is an action that shows it in the
// course's environment, a dotted line under it at rest. Elsewhere there is no such context, and code
// is code.

import type { MarkdownComponentProps } from '@tanstack/markdown/react';
import {
    createContext,
    isValidElement,
    type ReactElement,
    type ReactNode,
    useContext,
    useEffect,
    useMemo,
    useRef,
    useState,
} from 'react';

import { highlighterLoaded, loadHighlighter, namesLanguage, tokensOf, whenLoaded } from './highlight';
import { useText } from './i18n';
import { CopiedIcon, CopyIcon, CopyRefusedIcon } from './icons';
import { PictureBlock } from './Picture';

/** How long the action says what it did, in milliseconds. */
export const SAID_FOR = 2000;

const LANGUAGE = 'language-';

/** The text of a code's children: TanStack Markdown gives a custom code its text whole. */
function textOf(children: ReactNode): string {
    if (typeof children === 'string') {
        return children;
    }
    return Array.isArray(children) ? children.filter((child) => typeof child === 'string').join('') : '';
}

/**
 * The paths of the lesson a page gives its text: the path of the workspace a code's text names, or
 * null for none, and the show of one in the course's environment.
 */
export type PathLinks = { pathOf: (text: string) => string | null; show: (path: string) => void };

/** The paths of the lesson the text is drawn with: none but on the lesson's page. */
export const PathLinksContext = createContext<PathLinks | null>(null);

/**
 * The tokens of a block named `lang`, of `text`, or null while it is drawn as it is: before the
 * languages are loaded, when they cannot be, and when the block names none the library highlights.
 * A block drawn once they are loaded has its tokens at once.
 */
function useTokens(lang: string | undefined, text: string) {
    const [highlighter, setHighlighter] = useState(highlighterLoaded);
    const wanted = lang !== undefined && namesLanguage(lang);
    useEffect(() => {
        if (!wanted || highlighter !== null) {
            return;
        }
        // Whichever load succeeds — this block's, or a later block's when this one's chunk could not be
        // had — the block is drawn anew by its tokens.
        const stop = whenLoaded((loaded) => setHighlighter(() => loaded));
        loadHighlighter().catch(() => undefined);
        return stop;
    }, [wanted, highlighter]);
    return useMemo(
        () => (lang === undefined || highlighter === null ? null : tokensOf(highlighter, lang, text)),
        [highlighter, lang, text],
    );
}

/**
 * Code: of a block — the class names its language — drawn by its tokens; within a line, as it is, or,
 * when it names a path of the lesson, as the action that shows it.
 */
export function Code({ className, children }: MarkdownComponentProps<'code'>) {
    const t = useText();
    const links = useContext(PathLinksContext);
    const lang = className?.startsWith(LANGUAGE) ? className.slice(LANGUAGE.length) : undefined;
    const text = textOf(children);
    const tokens = useTokens(lang, text);
    // Code within a line has no class: a block's names its language, if only an empty one.
    const path = className === undefined && links !== null ? links.pathOf(text) : null;
    if (path !== null && links !== null) {
        return (
            <button type="button" className="md-path" title={t.code.showInIDE} onClick={() => links.show(path)}>
                <code>{children}</code>
            </button>
        );
    }
    if (tokens === null) {
        return <code className={className}>{children}</code>;
    }
    return (
        <code className={className}>
            {tokens.map((token, i) =>
                token.className === undefined ? (
                    token.value
                ) : (
                    // The tokens of a text never change but with it: their place is their key.
                    // biome-ignore lint/suspicious/noArrayIndexKey: see above
                    <span key={i} className={`tok-${token.className}`}>
                        {token.value}
                    </span>
                ),
            )}
        </code>
    );
}

type Said = 'none' | 'copied' | 'selected';

/** The keys that copy what is selected, on the system of the browser `agent` names: ⌘C on Apple's, Ctrl+C on any other. */
export function keysToCopy(agent: string): string {
    return /Macintosh|Mac OS X|iPhone|iPad/.test(agent) ? '⌘C' : 'Ctrl+C';
}

/** A block of code, with the action that copies it; a block in the language svg is the picture it holds (Picture.tsx). */
export function CodeBlock(props: MarkdownComponentProps<'pre'>) {
    const lang = (props as { 'data-lang'?: unknown })['data-lang'];
    const block = <Block {...props} />;
    if (typeof lang === 'string' && lang.toLowerCase() === 'svg') {
        return (
            <PictureBlock
                text={textOf(isValidElement(props.children) ? childrenOf(props.children) : null)}
                block={block}
            />
        );
    }
    return block;
}

/** The children of an element of React: the code of a block holds its text. */
function childrenOf(element: ReactElement): ReactNode {
    return (element.props as { children?: ReactNode }).children;
}

/** A block of code, with the action that copies it. */
function Block(props: MarkdownComponentProps<'pre'>) {
    const t = useText();
    const block = useRef<HTMLPreElement>(null);
    const timer = useRef<number | undefined>(undefined);
    const present = useRef(true);
    const [said, setSaid] = useState<Said>('none');
    useEffect(() => {
        present.current = true;
        return () => {
            present.current = false;
            window.clearTimeout(timer.current);
        };
    }, []);

    const say = (what: Said) => {
        if (!present.current) {
            return;
        }
        setSaid(what);
        window.clearTimeout(timer.current);
        timer.current = window.setTimeout(() => setSaid('none'), SAID_FOR);
    };
    const copy = async () => {
        const pre = block.current;
        if (pre === null) {
            return;
        }
        // The clipboard refused, or there is none: the text is selected, for the keys to copy.
        const select = () => {
            if (!present.current) {
                return;
            }
            const range = document.createRange();
            range.selectNodeContents(pre);
            const selection = window.getSelection();
            selection?.removeAllRanges();
            selection?.addRange(range);
            say('selected');
        };
        // With no clipboard, as on a page not served securely, there is no navigator.clipboard at all.
        try {
            await navigator.clipboard.writeText(pre.textContent ?? '');
            say('copied');
        } catch {
            select();
        }
    };

    return (
        <div className={said === 'none' ? 'md-code' : `md-code md-code-${said}`}>
            <pre ref={block} {...props} />
            <button type="button" className="md-copy" aria-label={t.code.copy} onClick={copy}>
                {said === 'copied' ? <CopiedIcon /> : said === 'selected' ? <CopyRefusedIcon /> : <CopyIcon />}
            </button>
            <span className="md-copy-said" aria-live="polite">
                {said === 'copied'
                    ? t.code.copied
                    : said === 'selected'
                      ? t.code.selected(keysToCopy(navigator.userAgent))
                      : ''}
            </span>
        </div>
    );
}
