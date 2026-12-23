// The tutor's text drawn by its Markdown, as DECISIONS.md, entry 24, decided on 2026-12-13: TanStack
// Markdown parses it and draws it into elements of React, no HTML of a string, and the look is
// gradus's own, markdown.css. What the text may not do, it does not: a picture is not drawn, for
// the browser would fetch it from the network and nothing leaves the learner's machine but the call
// to the model — its words stand in its place —, but a block of code in the language svg is the
// picture it holds, drawn by the browser as an image that loads nothing (Picture.tsx, decided on
// 2026-12-14); HTML is shown as text; a link opens a new tab,
// with no address of gradus passed on, and only one to the web: any other, a footnote's among them,
// is its words alone. A heading is a line of bold, not a heading of the page, and nothing of the
// text takes an id, which two messages would repeat. A line break is kept, as when the text was
// drawn as text. The message the model is still writing is drawn as it stands, its last block cut
// where it is not yet whole. A block of code is highlighted, and copied by an action of its own, as
// decided on 2026-12-14 (Code.tsx); its code is drawn whole as it grows, not the library's groups of
// lines, which it keeps only with no code of gradus's own. A formula in LaTeX is drawn, as decided on
// 2026-12-23 (formulas.ts, Formula.tsx).
import { streamingMarkdownExtension } from '@tanstack/markdown/extensions/streaming';
import { type MarkdownComponentProps, Markdown as Render } from '@tanstack/markdown/react';
import { memo } from 'react';

import { Code, CodeBlock, PathLinksContext } from './Code';
import { Formula } from './Formula';
import { FORMULA, formulasExtension } from './formulas';
import { WritingContext } from './Picture';
import './theme.css';
import './markdown.css';

const WEB = /^https?:\/\//i;

/**
 * The address a link or a picture of the text keeps, or null for none, which leaves its words: a
 * link to the web as the parser made it safe, never a picture.
 */
export function addressOf(_url: string, kind: 'link' | 'image', safe: string): string | null {
    return kind === 'link' && WEB.test(safe) ? safe : null;
}

/**
 * A link of the text: one to the web opens a new tab, which neither reaches back to gradus nor
 * learns its address; any other — a footnote's, within the page — is its words.
 */
function Link({ href, title, children }: MarkdownComponentProps<'a'>) {
    if (href === undefined || !WEB.test(href)) {
        return <>{children}</>;
    }
    return (
        <a href={href} title={title} target="_blank" rel="noopener noreferrer">
            {/* A path of the lesson within a link is the link's words: an action inside an action is none. */}
            <PathLinksContext.Provider value={null}>{children}</PathLinksContext.Provider>
        </a>
    );
}

/** A heading of the text: a line of bold in the text's own place, with no id; the library's hidden one of its footnotes is not drawn. */
function Heading({ className, children }: MarkdownComponentProps<'h2'>) {
    return className === 'sr-only' ? null : <p className="md-heading">{children}</p>;
}

/** An item of a list, with no id: the library gives footnotes theirs, which two messages would repeat. */
function Item({ id: _id, ...props }: MarkdownComponentProps<'li'>) {
    return <li {...props} />;
}

const components = {
    a: Link,
    code: Code,
    h1: Heading,
    h2: Heading,
    h3: Heading,
    h4: Heading,
    h5: Heading,
    h6: Heading,
    li: Item,
    pre: CodeBlock,
    [FORMULA]: Formula,
};
const streaming = [streamingMarkdownExtension(), formulasExtension(true)];
const whole = [formulasExtension(false)];

/**
 * The text drawn by its Markdown, in a block of the class md and the one given; writing, as the model writes it.
 * Drawn again only when what it is given changes: a lesson kept hidden is not parsed again on each
 * event of the course.
 */
export const Markdown = memo(function Markdown({
    text,
    className,
    writing = false,
}: {
    text: string;
    className?: string;
    writing?: boolean;
}) {
    return (
        <div className={className === undefined ? 'md' : `md ${className}`}>
            <WritingContext.Provider value={writing}>
                <Render
                    urlTransform={addressOf}
                    components={components}
                    headingIds={false}
                    extensions={writing ? streaming : whole}
                >
                    {text}
                </Render>
            </WritingContext.Provider>
        </div>
    );
});
