// The IDE of the lesson (DECISIONS.md, entry 35), in the main area of the lesson's screen, as the
// boards of the lesson with the IDE draw it (draft/mockup/README.md, "The lesson with the IDE"):
// code-server of the course's container in an iframe, edge to edge, once it runs; until then, and
// once it has fallen, a card of its state in its place, in the colours of gradus, each with the one
// action the board gives it.
//
// The state is the course's stream's, and the answer of the server to an action where the stream
// may not give it (comesAlone). The screen asks the server to start the container when the image is
// built, once each time it comes to that state: when the screen comes with the image built, and when
// a build ends. Checking Docker again is a start too: with the image built it starts the container,
// and otherwise the server answers with the image's state. The image is built only by the learner's
// action here; a container that fell is started again only by theirs.
import { createContext, Fragment, type ReactNode, useCallback, useContext, useEffect, useRef, useState } from 'react';

import './ide.css';
import { buildEnvironment as buildOnServer, type IDEState, type Started, startIDE as startOnServer } from './api';
import { EnvironmentImageIcon, EnvironmentStartingIcon, EnvironmentWarningIcon } from './icons';
import { comesAlone, crashedOf, doneOf, elapsedOf, failedOf, stepOf, tailOf, viewOf } from './ide';

/** Starts the IDE of the course with the id; by default on gradus's server. */
export type StartIDE = (id: string) => Promise<Started>;

/** Builds the image of the courses' containers; by default on gradus's server. */
export type BuildEnvironment = () => Promise<Started>;

/** The hosts the build of the image downloads from, by what each gives (DECISIONS.md, entry 35). */
const HOSTS: [string, string][] = [
    ['code-server', 'registry-1.docker.io, auth.docker.io, production.cloudfront.docker.com'],
    ['Go', 'go.dev, dl.google.com'],
    ['gopls', 'proxy.golang.org, storage.googleapis.com, sum.golang.org'],
    ['Расширение Go', 'open-vsx.org, openvsx.eclipsecontent.org'],
    ['gcc', 'snapshot.debian.org'],
];

const START_FAILED = 'Не удалось запустить IDE. Попробуйте ещё раз.';
const BUILD_FAILED = 'Не удалось начать сборку. Попробуйте ещё раз.';

/** The path a show waits to open once the IDE runs, which a card of its state names. */
const Waiting = createContext<string | null>(null);

/**
 * The IDE of the lesson, or the card of its state; waiting is the path of the lesson's files the
 * learner asked to show while the IDE did not run (DECISIONS.md, entry 35, the paths of the lesson's
 * files), which each card says will open.
 */
export function IDE({
    waiting = null,
    ...props
}: {
    id: string;
    state: IDEState | null;
    start?: StartIDE;
    build?: BuildEnvironment;
    waiting?: string | null;
}) {
    return (
        <Waiting.Provider value={waiting}>
            <Area {...props} />
        </Waiting.Provider>
    );
}

function Area({
    id,
    state,
    start = startOnServer,
    build = buildOnServer,
}: {
    id: string;
    state: IDEState | null;
    start?: StartIDE;
    build?: BuildEnvironment;
}) {
    // The state shown: the stream's, or an answer's that came after it.
    const [shown, setShown] = useState<IDEState | null>(state);
    useEffect(() => {
        if (state !== null) {
            setShown(state);
        }
    }, [state]);
    const view = viewOf(shown);
    // What failed is said on the card it failed on, and goes with it.
    const [failure, setFailure] = useState<{ view: string; said: string } | null>(null);
    useEffect(() => {
        setFailure((was) => (was === null || was.view === view ? was : null));
    }, [view]);
    // A press of the learner's on its way: another asks nothing more.
    const pressed = useRef(false);

    const act = useCallback(async (action: () => Promise<Started>, failed: string, on: string) => {
        setFailure(null);
        try {
            const answer = await action();
            if (comesAlone(answer.state)) {
                setShown(answer.state);
            }
        } catch {
            setFailure({ view: on, said: failed });
        }
    }, []);
    const press = (action: () => Promise<Started>, failed: string) => async () => {
        if (pressed.current) {
            return;
        }
        pressed.current = true;
        try {
            await act(action, failed, view);
        } finally {
            pressed.current = false;
        }
    };
    const startContainer = press(() => start(id), START_FAILED);
    const buildImage = press(build, BUILD_FAILED);

    // Once each time the image is built — the screen came with it so, or a build ended —, whatever
    // the learner pressed meanwhile.
    const asked = useRef(false);
    useEffect(() => {
        if (shown?.state !== 'built') {
            asked.current = false;
            return;
        }
        if (!asked.current) {
            asked.current = true;
            void act(() => start(id), START_FAILED, 'starting');
        }
    }, [shown, act, start, id]);

    if (view === 'unknown' || shown === null) {
        return <section aria-label="IDE урока" className="ide" />;
    }
    if (view === 'running' && shown.address) {
        return (
            <section aria-label="IDE урока" className="ide ide-running">
                <iframe key={shown.address} className="ide-frame" title="IDE урока" src={shown.address} />
            </section>
        );
    }
    const failed = failure?.view === view && (
        <p role="alert" className="ide-failure">
            {failure.said}
        </p>
    );
    const action = (label: string, onClick: () => void) => (
        <button type="button" className="ide-action" onClick={onClick}>
            {label}
        </button>
    );
    switch (view) {
        case 'no-docker':
            return (
                <Card icon={<EnvironmentWarningIcon />} title="Нужен Docker">
                    <p className="ide-text">
                        IDE урока и проверки тьютора работают в контейнере курса, а контейнер запускает Docker. gradus
                        не нашёл Docker на этой машине, или его служба не отвечает.
                    </p>
                    <p className="ide-text">
                        Установите Docker и запустите его службу. Работает ли он, покажет команда в терминале:
                    </p>
                    <code className="ide-command">docker info</code>
                    {action('Проверить снова', () => void startContainer())}
                    {failed}
                    <p className="ide-note">Чат с тьютором работает и без IDE.</p>
                </Card>
            );
        case 'no-access':
            return (
                <Card icon={<EnvironmentWarningIcon />} title="Нет доступа к Docker">
                    <p className="ide-text">
                        Docker на этой машине есть, но gradus не может к нему обратиться: ваш пользователь не в группе{' '}
                        <span className="ide-word">docker</span>.
                    </p>
                    <p className="ide-text">
                        Добавьте себя в группу, войдите в систему заново и снова запустите gradus:
                    </p>
                    <code className="ide-command">sudo usermod -aG docker $USER</code>
                    <p className="ide-note">
                        Группа docker даёт права администратора на этой машине — так у любого пользователя Docker.
                    </p>
                    {action('Проверить снова', () => void startContainer())}
                    {failed}
                    <p className="ide-note">Чат с тьютором работает и без IDE.</p>
                </Card>
            );
        case 'not-built':
            return (
                <Card icon={<EnvironmentImageIcon />} title="Соберите среду курса">
                    <p className="ide-text">
                        Среда курса — контейнер с IDE и инструментами Go: code-server, Go, gopls и gcc для детектора
                        гонок. В нём вы пишете код урока, и в нём тьютор запускает проверки. Пока идёт курс, у
                        контейнера нет сети, а из ваших файлов он видит только папку с кодом курса.
                    </p>
                    <dl className="ide-facts">
                        <dt>Сборка</dt>
                        <dd>
                            один раз на этой машине, для всех курсов; заново — когда новая версия gradus меняет состав
                            среды
                        </dd>
                        <dt>Время</dt>
                        <dd>1–2 минуты при быстрой сети</dd>
                        <dt>Загрузка</dt>
                        <dd>около 600 МБ</dd>
                        <dt>На диске</dt>
                        <dd>около 2,3 ГБ</dd>
                    </dl>
                    <div className="ide-hosts">
                        <div className="ide-hosts-title">Откуда скачивается</div>
                        <dl className="ide-hosts-list">
                            {HOSTS.map(([what, hosts]) => (
                                <Fragment key={what}>
                                    <dt>{what}</dt>
                                    <dd>{hosts}</dd>
                                </Fragment>
                            ))}
                        </dl>
                    </div>
                    <p className="ide-note">
                        Всё — точных версий и проверяется по контрольным суммам и подписям. Скачиваются только
                        программы, ваши данные никуда не уходят.
                    </p>
                    {action('Собрать среду', () => void buildImage())}
                    {failed}
                    <p className="ide-note">Пока среда собирается, чат и карточка урока работают.</p>
                </Card>
            );
        case 'building':
            return (
                <Card icon={<EnvironmentImageIcon />} title="Среда собирается">
                    <Progress state={shown} />
                    <Output lines={tailOf(shown.output)} />
                    <p className="ide-note">
                        Сборка идёт один раз. Пока она идёт, можно читать урок и спрашивать тьютора в чате; IDE
                        откроется сама, когда среда будет готова.
                    </p>
                </Card>
            );
        case 'failed': {
            const { said, lines } = failedOf(shown);
            return (
                <Card icon={<EnvironmentWarningIcon />} title="Среда не собралась" fault>
                    <p className="ide-text">{said}</p>
                    <Output lines={lines} />
                    <p className="ide-text">
                        Чаще всего причина в сети: один из адресов не ответил. Шаги, которые уже прошли, Docker
                        сохранил, и новая сборка начнётся с того, на котором эта остановилась.
                    </p>
                    {action('Собрать снова', () => void buildImage())}
                    {failed}
                    <p className="ide-note">Чат с тьютором работает и без IDE.</p>
                </Card>
            );
        }
        case 'crashed': {
            const { said, error } = crashedOf(shown);
            return (
                <Card icon={<EnvironmentWarningIcon />} title="IDE остановилась" fault>
                    <p className="ide-text">{said}</p>
                    {error !== null && <Output lines={[error]} label={null} />}
                    <p className="ide-text">
                        Код урока цел: сохранённые файлы лежат в папке курса. Правки, не сохранённые в открытых
                        вкладках, могли пропасть.
                    </p>
                    {action('Перезапустить', () => void startContainer())}
                    {failed}
                    <p className="ide-note">Чат с тьютором работает и без IDE.</p>
                </Card>
            );
        }
        default:
            // Starting, or about to start: the workbench replaces the card once code-server answers. A
            // start that failed — gradus stopping, the server not reached — is asked for again by the
            // learner: no state will come that asks for it.
            return (
                <Card icon={<EnvironmentStartingIcon />} title="IDE запускается">
                    <p className="ide-text">
                        Запускаем контейнер курса и code-server в нём. Обычно это несколько секунд.
                    </p>
                    {failed}
                    {failed && action('Попробовать снова', () => void startContainer())}
                </Card>
            );
    }
}

/** A card of a state in the IDE's place: its mark, «Среда курса» over its heading, and what it says. */
function Card({
    icon,
    title,
    fault = false,
    children,
}: {
    icon: ReactNode;
    title: string;
    fault?: boolean;
    children: ReactNode;
}) {
    return (
        <section aria-label="IDE урока" className="ide">
            <div className={fault ? 'ide-card ide-card-fault' : 'ide-card'}>
                <div className="ide-head">
                    {icon}
                    <div className="ide-names">
                        <div className="ide-label">Среда курса</div>
                        <h2 className="ide-title">{title}</h2>
                    </div>
                </div>
                {children}
                <WaitingLine />
            </div>
        </section>
    );
}

/** That the file the learner asked to show opens once the IDE runs: its name, the last of its path. */
function WaitingLine() {
    const waiting = useContext(Waiting);
    if (waiting === null) {
        return null;
    }
    return (
        <p className="ide-note ide-waiting">
            Откроется <code className="ide-word">{waiting.slice(waiting.lastIndexOf('/') + 1)}</code>
        </p>
    );
}

/** The step a build is at, how long it has run, and a bar of the steps it has done. */
function Progress({ state }: { state: IDEState }) {
    const now = useNow();
    const done = doneOf(state.step);
    const began = state.startedAt === undefined ? Number.NaN : Date.parse(state.startedAt);
    return (
        <div className="ide-progress">
            <div className="ide-step">
                <span className="ide-step-name">{state.step ? stepOf(state.step) : 'Сборка началась'}</span>
                {!Number.isNaN(began) && <span className="ide-elapsed">{elapsedOf(now - began)}</span>}
            </div>
            <div
                role="progressbar"
                aria-label="Сборка среды"
                aria-valuemin={0}
                aria-valuemax={done?.of ?? 1}
                aria-valuenow={done?.done ?? 0}
                className="ide-bar"
            >
                <div className="ide-bar-done" style={{ width: done ? `${(done.done / done.of) * 100}%` : '0%' }} />
            </div>
        </div>
    );
}

/** The time now, a second at a time. */
function useNow(): number {
    const [now, setNow] = useState(() => Date.now());
    useEffect(() => {
        const tick = setInterval(() => setNow(Date.now()), 1000);
        return () => clearInterval(tick);
    }, []);
    return now;
}

/** Lines of a build's output, or what failed, in monospace, wrapped; under a label, unless it is null. */
function Output({ lines, label = 'Вывод сборки' }: { lines: string[]; label?: string | null }) {
    if (lines.length === 0) {
        return null;
    }
    const box = (
        <div className="ide-output">
            {lines.map((line, i) => (
                // biome-ignore lint/suspicious/noArrayIndexKey: the lines are drawn anew, in their order, each time
                <div key={i} className="ide-output-line">
                    {line}
                </div>
            ))}
        </div>
    );
    if (label === null) {
        return box;
    }
    return (
        <div className="ide-output-block">
            <div className="ide-output-label">{label}</div>
            {box}
        </div>
    );
}
