// gradus's own runtime for the files of draft/mockup/. serve.mjs serves it as /support.js, the
// script each *.dc.html names in its head, so a browser draws a screen and runs its mechanics
// without the runtime of the design canvas, which is not in the repository.
//
// It does what those files use of the canvas's runtime, and nothing more:
//   - {{ path }} in text and in attributes: a dotted lookup in the values of renderVals(), or one
//     of the literals true, false, null and a number;
//   - an attribute on<Event>="{{ handler }}": the handler is called on that event;
//   - <sc-if value="{{ path }}">: its content is drawn while the value is truthy;
//   - <helmet>: its content goes into the head;
//   - the class Component of the script marked data-dc-script, with state, setState and
//     renderVals.
// A tag sc-*, dc-* or x-import it does not know is an error, so that a newer file cannot be drawn
// silently wrong.
//
// A node of the template is drawn by one node of the page, made once and then only updated: an
// element keeps its focus, a slider its drag and a field its caret while the state changes.
//
// It is a classic script, as the files load it, and it keeps its parts in DCRuntime for the tests.
(function (root) {
    'use strict';

    // What stands between the braces is trimmed by parse, not by the pattern: white space matched on
    // both sides of the path would be tried in every split, in time that grows with its cube.
    const HOLE = /\{\{([^{}]*)\}\}/g;

    // The text of a text node or of an attribute as its parts: plain strings and holes, each
    // { path }. null when the text has no hole.
    function parse(text) {
        const parts = [];
        let last = 0;
        let found = false;
        for (const match of text.matchAll(HOLE)) {
            found = true;
            if (match.index > last) {
                parts.push(text.slice(last, match.index));
            }
            parts.push({ path: match[1].trim() });
            last = match.index + match[0].length;
        }
        if (!found) {
            return null;
        }
        if (last < text.length) {
            parts.push(text.slice(last));
        }
        return parts;
    }

    // The value a hole names: a literal, or a dotted path in vals. A path that leads nowhere is
    // undefined.
    function lookup(vals, path) {
        if (path === 'true') {
            return true;
        }
        if (path === 'false') {
            return false;
        }
        if (path === 'null') {
            return null;
        }
        if (path !== '' && !Number.isNaN(Number(path))) {
            return Number(path);
        }
        let value = vals;
        for (const key of path.split('.')) {
            if (value === null || value === undefined) {
                return undefined;
            }
            value = value[key];
        }
        return value;
    }

    // The value of parsed text: the raw value when the text is one hole, a string otherwise, with
    // nothing for null and undefined.
    function evaluate(parts, vals) {
        if (parts.length === 1 && typeof parts[0] !== 'string') {
            return lookup(vals, parts[0].path);
        }
        let out = '';
        for (const part of parts) {
            if (typeof part === 'string') {
                out += part;
            } else {
                const value = lookup(vals, part.path);
                out += value === null || value === undefined ? '' : String(value);
            }
        }
        return out;
    }

    // The DOM event of an attribute on<Event>. onChange is the event input, as the canvas's
    // runtime has it: a field reports each keystroke and a slider each step.
    function eventOf(name) {
        const lower = name.toLowerCase();
        if (!lower.startsWith('on') || lower.length === 2) {
            return null;
        }
        return lower === 'onchange' ? 'input' : lower.slice(2);
    }

    class DCLogic {
        constructor(props) {
            this.props = props || {};
            this.state = {};
        }

        setState(patch) {
            const change = typeof patch === 'function' ? patch(this.state, this.props) : patch;
            this.state = Object.assign({}, this.state, change);
            this.forceUpdate();
        }

        forceUpdate() {
            if (this.__render) {
                this.__render();
            }
        }

        renderVals() {
            return {};
        }
    }

    // What to draw for a node of the template: a text, an element, or the content of an sc-if.
    // null for what is not drawn: a comment and a helmet, whose content mount moves to the head.
    function plan(tpl) {
        if (tpl.nodeType === 3) {
            return { kind: 'text', tpl, parts: parse(tpl.data), node: null };
        }
        if (tpl.nodeType !== 1) {
            return null;
        }
        const tag = tpl.localName;
        if (tag === 'helmet') {
            return null;
        }
        if (tag === 'sc-if') {
            const value = parse(tpl.getAttribute('value') || '');
            if (!value || value.length !== 1 || typeof value[0] === 'string') {
                throw new Error('<sc-if> needs value="{{ path }}"');
            }
            return { kind: 'if', path: value[0].path, children: plans(tpl) };
        }
        if (/^(sc|dc)-/.test(tag) || tag === 'x-import') {
            throw new Error('<' + tag + '> is not a tag this runtime draws');
        }
        const dynamic = [];
        for (const attr of Array.from(tpl.attributes)) {
            const parts = parse(attr.value);
            if (!parts) {
                continue;
            }
            const event = eventOf(attr.name);
            if (!event) {
                dynamic.push({ name: attr.name, parts });
            } else if (parts.length === 1 && typeof parts[0] !== 'string') {
                dynamic.push({ name: attr.name, event, path: parts[0].path });
            } else {
                throw new Error(attr.name + ' needs one handler, as "{{ handler }}"');
            }
        }
        return { kind: 'el', tpl, dynamic, children: plans(tpl), node: null };
    }

    function plans(tpl) {
        const out = [];
        for (let child = tpl.firstChild; child; child = child.nextSibling) {
            const one = plan(child);
            if (one) {
                out.push(one);
            }
        }
        return out;
    }

    // Forgets the page's nodes of what an sc-if no longer draws: when it draws them again they
    // are made anew, as the canvas's runtime makes them, and a field in them is empty again.
    function forget(children) {
        for (const child of children) {
            if (child.kind !== 'if') {
                child.node = null;
            }
            if (child.children) {
                forget(child.children);
            }
        }
    }

    // The children to draw now, in the template's order: an sc-if gives its own when its value is
    // truthy, and none otherwise.
    function present(children, vals, out) {
        for (const child of children) {
            if (child.kind !== 'if') {
                out.push(child);
            } else if (lookup(vals, child.path)) {
                present(child.children, vals, out);
            } else {
                forget(child.children);
            }
        }
        return out;
    }

    // Sets an attribute to a value. value and checked are set as properties, so a field shows
    // them; false and nothing take an attribute away, but for aria-*, where "false" is a value.
    function setAttribute(el, name, value) {
        if (name === 'value' && 'value' in el) {
            const text = value === null || value === undefined ? '' : String(value);
            if (el.value !== text) {
                el.value = text;
            }
            return;
        }
        if (name === 'checked' && 'checked' in el) {
            el.checked = Boolean(value);
            return;
        }
        const aria = name.startsWith('aria-');
        if (value === null || value === undefined || (value === false && !aria)) {
            el.removeAttribute(name);
            return;
        }
        const text = value === true && !aria ? '' : String(value);
        if (el.getAttribute(name) !== text) {
            el.setAttribute(name, text);
        }
    }

    // The page's node of a planned node, made at the first call and updated at each.
    function realize(one, ctx) {
        if (one.kind === 'text') {
            if (!one.node) {
                one.node = ctx.doc.createTextNode('');
            }
            const value = one.parts ? evaluate(one.parts, ctx.vals) : one.tpl.data;
            const text = value === null || value === undefined ? '' : String(value);
            if (one.node.data !== text) {
                one.node.data = text;
            }
            return one.node;
        }
        if (!one.node) {
            one.node = one.tpl.cloneNode(false);
            for (const attr of one.dynamic) {
                one.node.removeAttribute(attr.name);
                if (attr.event) {
                    one.node.addEventListener(attr.event, (event) => {
                        const handler = lookup(ctx.vals, attr.path);
                        if (typeof handler === 'function') {
                            handler(event);
                        }
                    });
                }
            }
        }
        sync(one.node, one.children, ctx);
        for (const attr of one.dynamic) {
            if (!attr.event) {
                setAttribute(one.node, attr.name, evaluate(attr.parts, ctx.vals));
            }
        }
        return one.node;
    }

    // Makes the children of a node of the page those to draw now, in order. A node already among
    // them is never moved: what stands before it and is no longer drawn is taken out. A new node
    // is put in at its place, and what is left over at the end is taken out.
    //
    // The children on the page and the children to draw are both in the template's order, so
    // whatever stands before a node that stays is not to be drawn any more.
    function sync(parent, children, ctx) {
        let current = parent.firstChild;
        for (const child of present(children, ctx.vals, [])) {
            const node = realize(child, ctx);
            if (node.parentNode !== parent) {
                parent.insertBefore(node, current);
                continue;
            }
            while (current && current !== node) {
                const next = current.nextSibling;
                parent.removeChild(current);
                current = next;
            }
            current = node.nextSibling;
        }
        while (current) {
            const next = current.nextSibling;
            parent.removeChild(current);
            current = next;
        }
    }

    // The class Component of the screen's script. The script is the file's own text, of the
    // repository, and it is run as the canvas's runtime runs it.
    //
    // Running code made from text is what this runtime is for, so SonarCloud's rule against it,
    // javascript:S1523, is silenced on these two lines: the text is a screen of draft/mockup/, which
    // serve.mjs gives from that folder alone and to this machine alone (DECISIONS.md, entry 23). No
    // text from elsewhere reaches it.
    function component(script) {
        if (!script) {
            return class extends DCLogic {};
        }
        const make = new Function( // NOSONAR: the screen's own script, see above
            'DCLogic',
            script.textContent + '\nreturn typeof Component === "function" ? Component : null;',
        );
        const found = make(DCLogic); // NOSONAR: the screen's own script, see above
        if (!found) {
            throw new Error('the script of the screen declares no class Component');
        }
        return found;
    }

    // Draws the screen of a document: its <x-dc> gives way to what it draws, and each setState
    // draws again.
    function mount(doc) {
        const host = doc.querySelector('x-dc');
        if (!host) {
            throw new Error('the page has no <x-dc>');
        }
        for (const helmet of Array.from(host.querySelectorAll('helmet'))) {
            while (helmet.firstChild) {
                doc.head.appendChild(helmet.firstChild);
            }
        }
        const Component = component(doc.querySelector('script[data-dc-script]'));
        const logic = new Component({});
        const tree = plans(host);

        const rootNode = doc.createElement('div');
        rootNode.setAttribute('data-dc-root', '');
        rootNode.setAttribute('style', 'display: contents');
        host.parentNode.insertBefore(rootNode, host);
        host.parentNode.removeChild(host);

        const ctx = { doc, vals: {} };
        let drawing = false;
        let again = false;
        // A handler may change the state while the page is being drawn: an element that leaves
        // the page loses the focus, and its onBlur runs. Such a change is drawn right after.
        const render = () => {
            if (drawing) {
                again = true;
                return;
            }
            drawing = true;
            try {
                do {
                    again = false;
                    ctx.vals = logic.renderVals() || {};
                    sync(rootNode, tree, ctx);
                } while (again);
            } finally {
                drawing = false;
            }
        };
        logic.__render = render;
        render();
        if (typeof logic.componentDidMount === 'function') {
            logic.componentDidMount();
        }
        return { logic, root: rootNode, render };
    }

    // In a page: hide the template until it is drawn, then draw it, and show what went wrong.
    function start(doc) {
        const hide = doc.createElement('style');
        hide.textContent = 'x-dc{display:none}';
        doc.head.appendChild(hide);
        const run = () => {
            try {
                mount(doc);
            } catch (error) {
                const box = doc.createElement('pre');
                box.setAttribute('data-dc-error', '');
                box.setAttribute('style', 'margin: 0; padding: 24px; font: 14px/20px monospace; white-space: pre-wrap; color: #B00020; background: #FFFFFF');
                box.textContent = 'The mockup\'s runtime could not draw this screen:\n' + String(error && error.message ? error.message : error);
                doc.body.insertBefore(box, doc.body.firstChild);
                throw error;
            }
        };
        if (doc.readyState === 'loading') {
            doc.addEventListener('DOMContentLoaded', run);
        } else {
            run();
        }
    }

    root.DCLogic = DCLogic;
    root.DCRuntime = { parse, lookup, evaluate, eventOf, setAttribute, DCLogic, mount, start };
    if (root.document && !root.DC_RUNTIME_MANUAL) {
        start(root.document);
    }
})(globalThis);
