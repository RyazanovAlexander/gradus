// A picture of the tutor's text, as DECISIONS.md, entry 24, decided on 2026-12-14 by a remark on the
// lesson's theory: a block of code in the language svg is drawn as the picture it holds, in the
// block's place, wherever the tutor's Markdown is drawn. The browser draws it as an image, an <img>
// of an address data: made of the block's text, and draws an image of SVG in its secure mode: no
// script runs and nothing outside the picture is loaded, so it reaches neither the network nor
// gradus's page. What could act once the picture is opened on its own, in a tab of its own, is
// taken out first: a script, a foreign object, an attribute of a script, a reference to anything
// outside it; and such a tab is of no origin, gradus's least of all. Its colours are the model's
// own. Its box keeps its proportions before it is drawn, so that the text after it does not move.
// Its name, for a reader of the screen, is its <title>, else a word of the interface. A block that
// is no picture of SVG, or that the browser cannot draw, is drawn as the block of code it is, so
// that the model's mistake is seen — but while the message is written, when the picture is not
// whole yet, the frame of a picture with a sketch drawn in it stands in its place (entry 39).

import { createContext, type ReactNode, useContext, useMemo, useState } from 'react';

import { useText } from './i18n';
import { WaitingPicture } from './Waiting';

const SVG = 'http://www.w3.org/2000/svg';
const XLINK = 'http://www.w3.org/1999/xlink';

/** Whether the text is drawn as the model writes it: a block not whole yet is a picture still drawn. */
export const WritingContext = createContext(false);

/**
 * A picture of SVG: its address, its name, the width it sets of its own in pixels, if any, and its
 * proportions, width to height, if its viewBox or its size gives them.
 */
export type Picture = { address: string; title: string | null; width: number | null; ratio: string | null };

/** The elements taken out of a picture: they run a script or hold a page of another language. */
const OUT = new Set(['script', 'foreignObject', 'iframe', 'object', 'embed']);

/** The root's start tag, past what may come before it (prologEnd). */
const ROOT = /^<svg\b([^>]*)>/;

/** A length in pixels, trimmed, as a number with no unit or with px. */
const PIXELS = /^(\d+(?:\.\d+)?)(?:\s*px)?$/;

/** The picture the text of a block holds, or null for none: XML whose root is an element svg of SVG. */
export function pictureOf(text: string): Picture | null {
    const document = new DOMParser().parseFromString(withNamespaces(text), 'image/svg+xml');
    const root = document.documentElement;
    if (
        document.getElementsByTagName('parsererror').length > 0 ||
        root.localName !== 'svg' ||
        root.namespaceURI !== SVG
    ) {
        return null;
    }
    for (const element of [...root.querySelectorAll('*')]) {
        if (OUT.has(element.localName) || (element.localName === 'style' && reachesOut(element.textContent ?? ''))) {
            element.remove();
        }
    }
    for (const element of [root, ...root.querySelectorAll('*')]) {
        for (const attribute of [...element.attributes]) {
            const name = attribute.localName.toLowerCase();
            if (
                name.startsWith('on') ||
                (name === 'href' && !attribute.value.trim().startsWith('#')) ||
                reachesOut(attribute.value)
            ) {
                element.removeAttributeNode(attribute);
            }
        }
    }
    const title = [...root.children].find((child) => child.localName === 'title')?.textContent?.trim();
    const svg = new XMLSerializer().serializeToString(root);
    return {
        address: `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`,
        title: title === undefined || title === '' ? null : title,
        width: pixels(root.getAttribute('width')),
        ratio: ratioOf(root),
    };
}

/**
 * Whether CSS could reach outside the picture: a url() not to an id of its own, an @import, or an
 * escape, which could spell either unseen.
 */
function reachesOut(css: string): boolean {
    if (/@import|\\/i.test(css)) {
        return true;
    }
    // By indexOf, not a pattern: a pattern of a url( and an optional ) backtracks on a long text.
    const lower = css.toLowerCase();
    let at = lower.indexOf('url(');
    while (at >= 0) {
        const close = css.indexOf(')', at + 4);
        if (!toOwnId(css.slice(at + 4, close < 0 ? undefined : close))) {
            return true;
        }
        at = close < 0 ? -1 : lower.indexOf('url(', close + 1);
    }
    return false;
}

/** Whether the inside of a url() names an id of the picture: a #, after spaces and a quote, if any. */
function toOwnId(inside: string): boolean {
    const start = inside.trimStart();
    const unquoted = start.startsWith('"') || start.startsWith("'") ? start.slice(1) : start;
    return unquoted.trimStart().startsWith('#');
}

/**
 * The text with SVG's namespace on its root, if the root has none, as HTML writes an svg inline, and
 * with XLink's, if the text uses it and the root does not declare it: else the image draws nothing,
 * or the text does not read as XML.
 */
function withNamespaces(text: string): string {
    const start = prologEnd(text);
    const root = ROOT.exec(text.slice(start));
    if (root === null) {
        return text;
    }
    const attributes = root[1] ?? '';
    let added = '';
    if (!/\sxmlns\s*=/.test(attributes)) {
        added += ` xmlns="${SVG}"`;
    }
    if (text.includes('xlink:') && !/\sxmlns:xlink\s*=/.test(attributes)) {
        added += ` xmlns:xlink="${XLINK}"`;
    }
    return `${text.slice(0, start)}<svg${added}${attributes}>${text.slice(start + root[0].length)}`;
}

/**
 * Where the root's start tag may begin: past the spaces, XML's declarations and the comments before
 * it, each to its first end. By indexOf, not a pattern: a pattern of them repeated backtracks
 * exponentially on a long run of them.
 */
function prologEnd(text: string): number {
    let at = 0;
    for (;;) {
        if (/\s/.test(text.charAt(at))) {
            at += 1;
            continue;
        }
        const [open, close] = text.startsWith('<?', at) ? ['<?', '?>'] : ['<!--', '-->'];
        const end = text.startsWith(open, at) ? text.indexOf(close, at + open.length) : -1;
        if (end < 0) {
            return at;
        }
        at = end + close.length;
    }
}

/** A length in pixels, or null for none or one of another unit: a percentage, auto. */
function pixels(value: string | null): number | null {
    const match = value === null ? null : PIXELS.exec(value.trim());
    return match === null || match[1] === undefined ? null : Number(match[1]);
}

/** The proportions of the picture, as CSS writes them: by its viewBox, else by its width and height in pixels. */
function ratioOf(root: Element): string | null {
    const box = (root.getAttribute('viewBox') ?? '')
        .trim()
        .split(/[\s,]+/)
        .map(Number);
    if (box.length === 4 && box.every(Number.isFinite) && (box[2] ?? 0) > 0 && (box[3] ?? 0) > 0) {
        return `${box[2]} / ${box[3]}`;
    }
    const [width, height] = [pixels(root.getAttribute('width')), pixels(root.getAttribute('height'))];
    return width !== null && height !== null && width > 0 && height > 0 ? `${width} / ${height}` : null;
}

/** The picture of a block's text, drawn as an image; or what stands in its place while there is none. */
export function PictureBlock({ text, block }: { text: string; block: ReactNode }) {
    const t = useText();
    const writing = useContext(WritingContext);
    const picture = useMemo(() => pictureOf(text), [text]);
    // The address the browser could not draw: the block is shown as code until the text changes.
    const [refused, setRefused] = useState<string | null>(null);

    if (picture === null || refused === picture.address) {
        return writing && picture === null ? <WaitingPicture label={t.picture.drawing} /> : block;
    }
    const name = picture.title ?? t.picture.name;
    return (
        <div className={picture.width === null ? 'md-picture md-picture-fill' : 'md-picture'}>
            <img
                src={picture.address}
                alt={name}
                width={picture.width ?? undefined}
                style={picture.ratio === null ? undefined : { aspectRatio: picture.ratio }}
                onError={() => setRefused(picture.address)}
            />
        </div>
    );
}
