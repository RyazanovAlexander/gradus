// The tests of runtime.js, on the small document of dom.mjs.

import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import vm from 'node:vm';
import { fileURLToPath } from 'node:url';

import { Comment, Document, Text, h, page } from './dom.mjs';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const RUNTIME = path.resolve(HERE, '../runtime.js');
const MOCKUP = path.resolve(HERE, '../../../draft/mockup');

// The runtime is a classic script: it is run as a browser runs it. With no document it only
// leaves its parts in DCRuntime.
vm.runInThisContext(fs.readFileSync(RUNTIME, 'utf8'), { filename: RUNTIME });
const { parse, lookup, evaluate, eventOf, setAttribute, mount, start, DCLogic } = globalThis.DCRuntime;

const COUNTER = `
class Component extends DCLogic {
    state = { count: 0, open: false, text: 'a' };
    renderVals() {
        return {
            count: this.state.count,
            open: this.state.open,
            closed: !this.state.open,
            text: this.state.text,
            more: () => this.setState({ count: this.state.count + 1 }),
            toggle: () => this.setState({ open: !this.state.open }),
            type: (event) => this.setState({ text: event.target.value }),
            user: { name: 'Ada' },
        };
    }
}`;

test('parse splits a text into strings and holes', () => {
    assert.equal(parse('plain text'), null);
    assert.equal(parse(''), null);
    assert.deepEqual(parse('{{ path }}'), [{ path: 'path' }]);
    assert.deepEqual(parse('{{a.b}}'), [{ path: 'a.b' }]);
    assert.deepEqual(parse('a {{b}} c {{ d }}'), ['a ', { path: 'b' }, ' c ', { path: 'd' }]);
    assert.deepEqual(parse('{{a}}{{b}}!'), [{ path: 'a' }, { path: 'b' }, '!']);
    assert.deepEqual(parse('{{ \t a.b \n }}'), [{ path: 'a.b' }]);
});

// A hole that is opened and never closed, after long white space, is read in linear time: a pattern
// that backtracks over the spaces took seconds here.
test('parse reads an unclosed hole after long white space at once', () => {
    const text = `{{${' '.repeat(2000)}x`;
    const started = performance.now();
    assert.equal(parse(text), null);
    assert.ok(performance.now() - started < 500, `parse took ${Math.round(performance.now() - started)} ms`);
});

test('lookup reads literals and dotted paths', () => {
    const vals = { a: { b: 7 }, zero: 0, name: 'x' };
    assert.equal(lookup(vals, 'true'), true);
    assert.equal(lookup(vals, 'false'), false);
    assert.equal(lookup(vals, 'null'), null);
    assert.equal(lookup(vals, '12'), 12);
    assert.equal(lookup(vals, '1.5'), 1.5);
    assert.equal(lookup(vals, 'a.b'), 7);
    assert.equal(lookup(vals, 'zero'), 0);
    assert.equal(lookup(vals, 'name'), 'x');
    assert.equal(lookup(vals, 'missing'), undefined);
    assert.equal(lookup(vals, 'missing.deeper'), undefined);
    assert.equal(lookup(vals, ''), undefined);
});

test('evaluate gives the raw value of one hole and a string of a mixed text', () => {
    const fn = () => {};
    assert.equal(evaluate(parse('{{ fn }}'), { fn }), fn);
    assert.equal(evaluate(parse('{{ n }}'), { n: 3 }), 3);
    assert.equal(evaluate(parse('a {{ n }} b'), { n: 3 }), 'a 3 b');
    assert.equal(evaluate(parse('[{{ none }}{{ nil }}]'), { nil: null }), '[]');
});

test('eventOf names the event of an attribute', () => {
    assert.equal(eventOf('onClick'), 'click');
    assert.equal(eventOf('onclick'), 'click');
    assert.equal(eventOf('onMouseEnter'), 'mouseenter');
    assert.equal(eventOf('onBlur'), 'blur');
    assert.equal(eventOf('onChange'), 'input');
    assert.equal(eventOf('on'), null);
    assert.equal(eventOf('value'), null);
    assert.equal(eventOf('aria-label'), null);
});

test('setAttribute sets value and checked as properties and drops what is false', () => {
    const input = h('input', {});
    setAttribute(input, 'value', 5);
    assert.equal(input.value, '5');
    setAttribute(input, 'value', null);
    assert.equal(input.value, '');
    setAttribute(input, 'checked', 1);
    assert.equal(input.checked, true);

    const div = h('div', {});
    setAttribute(div, 'value', 'x');
    assert.equal(div.getAttribute('value'), 'x');
    setAttribute(div, 'hidden', true);
    assert.equal(div.getAttribute('hidden'), '');
    setAttribute(div, 'hidden', false);
    assert.equal(div.hasAttribute('hidden'), false);
    setAttribute(div, 'title', 'a');
    setAttribute(div, 'title', undefined);
    assert.equal(div.hasAttribute('title'), false);
    setAttribute(div, 'aria-expanded', false);
    assert.equal(div.getAttribute('aria-expanded'), 'false');
    setAttribute(div, 'aria-expanded', true);
    assert.equal(div.getAttribute('aria-expanded'), 'true');
});

test('mount draws the text and the attributes of the template', () => {
    const doc = page(
        [h('div', { id: 'box', style: 'width: {{ count }}px', title: '{{ user.name }}' }, 'Count: {{ count }}, by {{ user.name }}{{ nothing }}')],
        COUNTER,
    );
    const { root } = mount(doc);

    assert.equal(doc.querySelector('x-dc'), null);
    assert.equal(root.parentNode, doc.body);
    const box = root.firstChild;
    assert.equal(box.getAttribute('id'), 'box');
    assert.equal(box.getAttribute('style'), 'width: 0px');
    assert.equal(box.getAttribute('title'), 'Ada');
    assert.equal(box.textContent, 'Count: 0, by Ada');
});

test('a hole alone in a text is empty when it names nothing', () => {
    const doc = page([h('p', null, '{{ nothing }}')], COUNTER);
    assert.equal(mount(doc).root.textContent, '');
});

test('an event calls its handler, and the new state is drawn into the same nodes', () => {
    const doc = page([h('button', { onClick: '{{ more }}' }, 'More'), h('span', null, '{{ count }}')], COUNTER);
    const { root } = mount(doc);
    const [button, span] = root.childNodes;

    assert.equal(button.hasAttribute('onClick'), false);
    button.dispatch('click');
    button.dispatch('click');

    assert.equal(span.textContent, '2');
    assert.deepEqual(root.childNodes, [button, span]);
});

test('onChange is the event input, and value is the property of a field', () => {
    const doc = page([h('input', { type: 'text', value: '{{ text }}', onChange: '{{ type }}' }), h('span', null, '{{ text }}')], COUNTER);
    const { root } = mount(doc);
    const [input, span] = root.childNodes;

    assert.equal(input.hasAttribute('value'), false);
    assert.equal(input.value, 'a');

    input.value = 'ab';
    input.dispatch('input');

    assert.equal(span.textContent, 'ab');
    assert.equal(input.value, 'ab');
    assert.equal(root.firstChild, input);
});

test('sc-if draws its content while its value is truthy, in the place it has in the template', () => {
    const doc = page(
        [
            h('button', { onClick: '{{ toggle }}' }, 'Toggle'),
            h('sc-if', { value: '{{ open }}', 'hint-placeholder-val': '{{ false }}' }, h('em', null, 'open'), ' and '),
            h('sc-if', { value: '{{ closed }}' }, h('i', null, 'closed')),
            h('b', null, 'end'),
        ],
        COUNTER,
    );
    const { root } = mount(doc);
    const [button, closed, end] = root.childNodes;

    assert.equal(root.textContent, 'Toggleclosedend');

    button.dispatch('click');
    assert.equal(root.textContent, 'Toggleopen and end');
    assert.equal(root.childNodes.length, 4);
    assert.equal(root.childNodes[0], button);
    assert.equal(root.childNodes[3], end);
    assert.equal(closed.parentNode, null);

    button.dispatch('click');
    assert.equal(root.textContent, 'Toggleclosedend');
    assert.equal(root.childNodes.length, 3);
    assert.equal(root.childNodes[0], button);
    assert.equal(root.childNodes[2], end);
});

// The list of the tests of sc-for, and a change of it.
const KITS = `
class Component extends DCLogic {
    state = { kits: [{ id: 'go', name: 'Go', purpose: { ru: 'Курсы по Go' } }, { id: 'abacus', name: 'Abacus', purpose: { ru: 'Счёты' } }], chosen: null };
    renderVals() {
        return {
            kits: this.state.kits,
            title: 'Наборы',
            choose: (event) => this.setState({ chosen: event.target.getAttribute('data-id') }),
            chosen: this.state.chosen,
            drop: () => this.setState({ kits: this.state.kits.slice(1) }),
            add: () => this.setState({ kits: [...this.state.kits, { id: 'rust', name: 'Rust', purpose: { ru: 'Курсы по Rust' } }] }),
            none: () => this.setState({ kits: undefined }),
        };
    }
}`;

test('sc-for draws its content for each item, in order, each reading its item by its name', () => {
    const doc = page(
        [
            h('h1', null, '{{ title }}'),
            h(
                'sc-for',
                { each: '{{ kits }}', as: 'kit' },
                h('a', { 'data-id': '{{ kit.id }}', title: '{{ title }}: {{ kit.name }}', onClick: '{{ choose }}' }, h('b', null, '{{ kit.name }}'), ' {{ kit.purpose.ru }}'),
            ),
            h('p', null, 'end'),
        ],
        KITS,
    );
    const { root, logic } = mount(doc);
    const tiles = () => root.childNodes.filter((node) => node.localName === 'a');
    assert.deepEqual(tiles().map((tile) => tile.textContent), ['Go Курсы по Go', 'Abacus Счёты']);
    // The values of the page are read too, and a handler of an item's node is the page's.
    assert.deepEqual(tiles().map((tile) => tile.getAttribute('title')), ['Наборы: Go', 'Наборы: Abacus']);
    tiles()[1].dispatch('click');
    assert.equal(logic.state.chosen, 'abacus');
    assert.equal(root.firstChild.textContent, 'Наборы');
    assert.equal(root.childNodes.at(-1).textContent, 'end');
});

test('sc-for keeps the nodes of the items that stay at their place, and takes out those of the items gone', () => {
    const doc = page([h('sc-for', { each: '{{ kits }}', as: 'kit' }, h('i', null, '{{ kit.name }}')), h('p', null, 'end')], KITS);
    const { root, logic } = mount(doc);
    const [go, abacus, end] = root.childNodes;
    logic.renderVals().add();
    assert.equal(root.textContent, 'GoAbacusRustend');
    assert.equal(root.childNodes[0], go);
    assert.equal(root.childNodes[1], abacus);
    assert.equal(root.childNodes[3], end);
    assert.equal(go.moves ?? 0, 0);
    // The first item gone, the others are drawn at their places, the first place by the first node.
    logic.renderVals().drop();
    assert.equal(root.textContent, 'AbacusRustend');
    assert.equal(root.childNodes[0], go);
    assert.equal(root.childNodes.length, 3);
    // No list draws nothing; a list again draws its items anew.
    logic.renderVals().none();
    assert.equal(root.textContent, 'end');
    logic.setState({ kits: [{ name: 'Go' }] });
    assert.equal(root.textContent, 'Goend');
    assert.notEqual(root.firstChild, go);
});

test('an sc-for inside an sc-if is drawn while the sc-if is, and its items anew when it is shown again', () => {
    const doc = page(
        [h('sc-if', { value: '{{ open }}' }, h('sc-for', { each: '{{ items }}', as: 'item' }, h('i', null, '{{ item }}')))],
        `class Component extends DCLogic {
    state = { open: true };
    renderVals() { return { open: this.state.open, items: ['a', 'b'] }; }
}`,
    );
    const { root, logic } = mount(doc);
    const first = root.firstChild;
    assert.equal(root.textContent, 'ab');
    logic.setState({ open: false });
    assert.equal(root.textContent, '');
    logic.setState({ open: true });
    assert.equal(root.textContent, 'ab');
    assert.notEqual(root.firstChild, first);
});

test('what stays on the page is never moved, whatever is hidden or shown before it', () => {
    const doc = page(
        [
            h('sc-if', { value: '{{ closed }}' }, h('nav', null, 'rail')),
            h('sc-if', { value: '{{ open }}' }, h('nav', null, 'panel'), h('hr', {})),
            h('main', null, h('button', { onClick: '{{ toggle }}' }, 'Toggle')),
            h('sc-if', { value: '{{ open }}' }, h('aside', null, 'chat')),
            h('footer', null, 'end'),
        ],
        COUNTER,
    );
    const { root } = mount(doc);
    const [, main, footer] = root.childNodes;
    const button = main.firstChild;

    button.dispatch('click');
    assert.equal(root.textContent, 'panelTogglechatend');
    button.dispatch('click');
    assert.equal(root.textContent, 'railToggleend');
    button.dispatch('click');

    assert.equal(root.moves ?? 0, 0);
    assert.equal(main.moves ?? 0, 0);
    assert.equal(root.childNodes[2], main);
    assert.equal(root.childNodes[4], footer);
    assert.equal(main.firstChild, button);
});

test('what an sc-if hides is made anew when it is shown again', () => {
    const doc = page(
        [h('button', { onClick: '{{ toggle }}' }, 'Toggle'), h('sc-if', { value: '{{ closed }}' }, h('form', null, h('input', { type: 'text' }), 'field'))],
        COUNTER,
    );
    const { root } = mount(doc);
    const button = root.firstChild;
    const form = root.childNodes[1];
    form.firstChild.value = 'typed';

    button.dispatch('click');
    assert.equal(root.childNodes.length, 1);
    button.dispatch('click');

    const again = root.childNodes[1];
    assert.notEqual(again, form);
    assert.notEqual(again.firstChild, form.firstChild);
    assert.equal(again.firstChild.value, '');
    assert.equal(again.textContent, 'field');
});

test('an sc-if inside an sc-if is drawn only when both are truthy', () => {
    const doc = page([h('sc-if', { value: '{{ closed }}' }, h('sc-if', { value: '{{ open }}' }, 'both'), 'outer')], COUNTER);
    assert.equal(mount(doc).root.textContent, 'outer');
});

test('a helmet goes to the head, and a comment is not drawn', () => {
    const doc = page([h('helmet', null, h('style', null, 'body{margin:0}')), new Comment('note'), h('p', null, 'text')], COUNTER);
    const { root } = mount(doc);

    assert.equal(doc.head.querySelector('style').textContent, 'body{margin:0}');
    assert.equal(root.childNodes.length, 1);
    assert.equal(root.textContent, 'text');
});

test('a page without a script is drawn as it is', () => {
    const doc = page([h('p', null, 'static {{ nothing }}')]);
    assert.equal(mount(doc).root.textContent, 'static ');
});

test('what the runtime does not know is an error', () => {
    const cases = [
        [[h('sc-each', { list: '{{ items }}' })], /<sc-each> is not a tag/],
        [[h('sc-for', { each: 'items', as: 'item' })], /<sc-for> needs each/],
        [[h('sc-for', { each: '{{ items }} and', as: 'item' })], /<sc-for> needs each/],
        [[h('sc-for', { each: '{{ items }}' })], /<sc-for> needs as="name"/],
        [[h('sc-for', { each: '{{ items }}', as: 'an item' })], /<sc-for> needs as="name"/],
        [[h('sc-for', { each: '{{ items }}', as: 'item' }, h('sc-each', {}))], /<sc-each> is not a tag/],
        [[h('sc-for', { each: '{{ user }}', as: 'item' }, 'x')], /<sc-for each="\{\{ user \}\}"> is given what is not a list/],
        [[h('div', null, h('dc-import', { name: 'Card' }))], /<dc-import> is not a tag/],
        [[h('x-import', {})], /<x-import> is not a tag/],
        [[h('sc-if', { value: 'open' }, 'x')], /<sc-if> needs value/],
        [[h('sc-if', {}, 'x')], /<sc-if> needs value/],
        [[h('sc-if', { value: 'is {{ open }}' }, 'x')], /<sc-if> needs value/],
        [[h('button', { onClick: 'do {{ more }}' })], /onClick needs one handler/],
    ];
    for (const [template, message] of cases) {
        assert.throws(() => mount(page(template, COUNTER)), message);
    }
});

test('a page without a template or without the class Component is an error', () => {
    assert.throws(() => mount(new Document()), /no <x-dc>/);
    assert.throws(() => mount(page([h('p', null, 'x')], 'const nothing = 1;')), /declares no class Component/);
});

test('a handler that is no function is not called, and renderVals may give nothing', () => {
    const doc = page([h('button', { onClick: '{{ count }}' }, '{{ count }}')], 'class Component extends DCLogic { renderVals() { return null; } }');
    const { root } = mount(doc);
    root.firstChild.dispatch('click');
    assert.equal(root.textContent, '');
});

test('a change of the state made while the page is drawn is drawn right after', () => {
    const doc = page([h('sc-if', { value: '{{ closed }}' }, h('button', { onClick: '{{ toggle }}' }, 'gone')), h('span', null, '{{ count }}')], COUNTER);
    const { root, logic } = mount(doc);
    const button = root.firstChild;

    // A browser calls onBlur when a focused element leaves the page: the handler runs inside the
    // drawing that removes it.
    const removeChild = root.removeChild.bind(root);
    root.removeChild = (node) => {
        root.removeChild = removeChild;
        logic.setState({ count: 5 });
        return removeChild(node);
    };
    button.dispatch('click');

    assert.equal(root.textContent, '5');
    assert.equal(root.childNodes.length, 1);
});

test('DCLogic takes a state as an object or as a function of the state, and tells when it is mounted', () => {
    const logic = new DCLogic();
    assert.deepEqual(logic.props, {});
    assert.deepEqual(logic.renderVals(), {});
    logic.setState({ a: 1 });
    logic.setState((state) => ({ b: state.a + 1 }));
    logic.forceUpdate();
    assert.deepEqual(logic.state, { a: 1, b: 2 });

    const doc = page(
        [h('p', null, '{{ at }}')],
        'class Component extends DCLogic { state = { at: "first" }; componentDidMount() { this.setState({ at: "mounted" }); } renderVals() { return this.state; } }',
    );
    assert.equal(mount(doc).root.textContent, 'mounted');
});

test('start hides the template, draws the page and shows what went wrong', () => {
    const good = page([h('p', null, 'ready')], COUNTER);
    start(good);
    assert.equal(good.head.querySelector('style').textContent, 'x-dc{display:none}');
    assert.equal(good.body.querySelector('div').textContent, 'ready');

    const bad = page([h('sc-each', {})], COUNTER);
    assert.throws(() => start(bad), /<sc-each>/);
    const box = bad.body.firstChild;
    assert.equal(box.hasAttribute('data-dc-error'), true);
    assert.match(box.textContent, /could not draw this screen:\n<sc-each> is not a tag/);

    const broken = page([h('p', null, 'x')], 'throw "a string";');
    assert.throws(() => start(broken), (error) => error === 'a string');
    assert.match(broken.body.firstChild.textContent, /a string$/);
});

test('start waits for a page that is still loading', () => {
    const doc = page([h('p', null, 'later')], COUNTER);
    doc.readyState = 'loading';
    start(doc);
    assert.notEqual(doc.querySelector('x-dc'), null);

    doc.listeners.get('DOMContentLoaded')();
    assert.equal(doc.querySelector('x-dc'), null);
    assert.equal(doc.body.querySelector('div').textContent, 'later');
});

test('the runtime does not start by itself where there is no document', () => {
    assert.equal(globalThis.document, undefined);
    assert.equal(globalThis.DCLogic, DCLogic);
});

test('in a page the runtime draws the screen by itself', () => {
    const document = page([h('p', null, '{{ count }} drawn')], COUNTER);
    vm.runInNewContext(fs.readFileSync(RUNTIME, 'utf8'), { document }, { filename: RUNTIME });
    assert.equal(document.querySelector('x-dc'), null);
    assert.equal(document.body.querySelector('div').textContent, '0 drawn');
});

test('the text node of the small document is what the runtime clones', () => {
    assert.equal(new Text('a').cloneNode().data, 'a');
    assert.equal(h('p', { a: 1 }, 'x', h('b', null, 'y')).cloneNode(true).textContent, 'xy');
});

// The files of the mockup, read as text: each uses only what the runtime draws. A new tag or a
// new shape of a hole fails here, before a browser draws it wrong.
test('the files of draft/mockup use only what the runtime knows', () => {
    const files = fs.readdirSync(MOCKUP).filter((name) => name.endsWith('.dc.html'));
    assert.ok(files.length > 0);
    for (const name of files) {
        const text = fs.readFileSync(path.join(MOCKUP, name), 'utf8');
        const template = text.slice(text.indexOf('<x-dc>'), text.indexOf('</x-dc>'));
        assert.ok(template.length > 0, `${name}: no <x-dc>`);

        assert.match(text, /<script src="\.\/support\.js"><\/script>/, `${name}: does not load ./support.js`);
        assert.match(text, /<script type="text\/x-dc" data-dc-script[^>]*>\s*class Component extends DCLogic/, `${name}: no class Component`);

        const tags = new Set([...template.matchAll(/<((?:sc|dc)-[a-z-]+|x-import)\b/g)].map((match) => match[1]));
        tags.delete('sc-if');
        tags.delete('sc-for');
        assert.deepEqual([...tags], [], `${name}: tags the runtime does not draw`);

        for (const [tag, value] of template.matchAll(/<sc-if\b[^>]*?\bvalue="([^"]*)"/g)) {
            assert.match(value, /^\{\{\s*[\w.$]+\s*\}\}$/, `${name}: ${tag}`);
        }
        for (const [tag, value, as] of template.matchAll(/<sc-for\b[^>]*?\beach="([^"]*)"[^>]*?\bas="([^"]*)"/g)) {
            assert.match(value, /^\{\{\s*[\w.$]+\s*\}\}$/, `${name}: ${tag}`);
            assert.match(as, /^[A-Za-z_$][\w$]*$/, `${name}: ${tag}`);
        }
        assert.equal(
            [...template.matchAll(/<sc-for\b/g)].length,
            [...template.matchAll(/<sc-for\b[^>]*?\beach="[^"]*"[^>]*?\bas="[^"]*"/g)].length,
            `${name}: an sc-for with no each or no as`,
        );
        for (const [attr, value] of template.matchAll(/\bon[A-Z][A-Za-z]*="([^"]*)"/g)) {
            assert.match(value, /^\{\{\s*[\w.$]+\s*\}\}$/, `${name}: ${attr}`);
        }
        const holes = template.replaceAll(/\{\{\s*[\w.$]+\s*\}\}/g, '');
        assert.equal(holes.includes('{{'), false, `${name}: a hole that is not a path`);
        assert.equal(holes.includes('}}'), false, `${name}: a hole that is not a path`);
    }
});
