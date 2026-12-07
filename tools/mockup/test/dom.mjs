// A document small enough to read, for the runtime's tests: the dev container has no browser and
// gradus takes no package for one. It has what runtime.js asks of a page and nothing else.

class Node {
    constructor() {
        this.parentNode = null;
        this.childNodes = [];
    }

    get firstChild() {
        return this.childNodes[0] ?? null;
    }

    get nextSibling() {
        if (!this.parentNode) {
            return null;
        }
        const siblings = this.parentNode.childNodes;
        return siblings[siblings.indexOf(this) + 1] ?? null;
    }

    insertBefore(node, before) {
        // A node put in where it already is has been moved: a browser takes its focus, its
        // selection and its scroll away. The tests count such moves.
        if (node.parentNode === this) {
            this.moves = (this.moves ?? 0) + 1;
        }
        if (node.parentNode) {
            node.parentNode.removeChild(node);
        }
        const at = before === null || before === undefined ? this.childNodes.length : this.childNodes.indexOf(before);
        if (at < 0) {
            throw new Error('insertBefore: the reference is not a child');
        }
        this.childNodes.splice(at, 0, node);
        node.parentNode = this;
        return node;
    }

    appendChild(node) {
        return this.insertBefore(node, null);
    }

    removeChild(node) {
        const at = this.childNodes.indexOf(node);
        if (at < 0) {
            throw new Error('removeChild: not a child');
        }
        this.childNodes.splice(at, 1);
        node.parentNode = null;
        return node;
    }
}

export class Text extends Node {
    constructor(data) {
        super();
        this.nodeType = 3;
        this.data = data;
    }

    get textContent() {
        return this.data;
    }

    cloneNode() {
        return new Text(this.data);
    }
}

export class Comment extends Node {
    constructor(data) {
        super();
        this.nodeType = 8;
        this.data = data;
    }

    get textContent() {
        return '';
    }
}

export class Element extends Node {
    constructor(localName, attrs = {}) {
        super();
        this.nodeType = 1;
        this.localName = localName;
        this.attrs = new Map(Object.entries(attrs).map(([name, value]) => [name, String(value)]));
        this.listeners = new Map();
        if (localName === 'input' || localName === 'textarea') {
            this.value = '';
        }
        if (localName === 'input') {
            this.checked = false;
        }
    }

    get attributes() {
        return [...this.attrs].map(([name, value]) => ({ name, value }));
    }

    getAttribute(name) {
        return this.attrs.has(name) ? this.attrs.get(name) : null;
    }

    hasAttribute(name) {
        return this.attrs.has(name);
    }

    setAttribute(name, value) {
        this.attrs.set(name, String(value));
    }

    removeAttribute(name) {
        this.attrs.delete(name);
    }

    cloneNode(deep) {
        const copy = new Element(this.localName, Object.fromEntries(this.attrs));
        if (deep) {
            for (const child of this.childNodes) {
                copy.appendChild(child.cloneNode(true));
            }
        }
        return copy;
    }

    addEventListener(type, listener) {
        if (!this.listeners.has(type)) {
            this.listeners.set(type, []);
        }
        this.listeners.get(type).push(listener);
    }

    // Calls the listeners of an event, as a browser would on that event.
    dispatch(type, event = {}) {
        for (const listener of this.listeners.get(type) ?? []) {
            listener({ type, target: this, ...event });
        }
    }

    get textContent() {
        return this.childNodes.map((child) => child.textContent).join('');
    }

    set textContent(value) {
        for (const child of [...this.childNodes]) {
            this.removeChild(child);
        }
        if (value !== '') {
            this.appendChild(new Text(String(value)));
        }
    }

    // The selectors the runtime uses: a tag, or a tag with one attribute, `script[data-dc-script]`.
    querySelectorAll(selector) {
        const [, tag, attr] = /^([a-z-]+)(?:\[([a-z-]+)\])?$/.exec(selector);
        const found = [];
        const walk = (node) => {
            for (const child of node.childNodes) {
                if (child.nodeType !== 1) {
                    continue;
                }
                if (child.localName === tag && (!attr || child.hasAttribute(attr))) {
                    found.push(child);
                }
                walk(child);
            }
        };
        walk(this);
        return found;
    }

    querySelector(selector) {
        return this.querySelectorAll(selector)[0] ?? null;
    }
}

export class Document {
    constructor() {
        this.head = new Element('head');
        this.body = new Element('body');
        this.readyState = 'complete';
        this.listeners = new Map();
    }

    createElement(localName) {
        return new Element(localName);
    }

    createTextNode(data) {
        return new Text(data);
    }

    querySelector(selector) {
        return this.head.querySelector(selector) ?? this.body.querySelector(selector);
    }

    addEventListener(type, listener) {
        this.listeners.set(type, listener);
    }
}

// An element with its attributes and children; a string among the children is a text.
export function h(localName, attrs, ...children) {
    const element = new Element(localName, attrs ?? {});
    for (const child of children) {
        element.appendChild(typeof child === 'string' ? new Text(child) : child);
    }
    return element;
}

// A page as a screen's file gives it: the template in <x-dc> and the class Component in the script
// after it. Without a script the page has none.
export function page(template, script) {
    const doc = new Document();
    doc.body.appendChild(h('x-dc', null, ...template));
    if (script !== undefined) {
        doc.body.appendChild(h('script', { type: 'text/x-dc', 'data-dc-script': '' }, script));
    }
    return doc;
}
