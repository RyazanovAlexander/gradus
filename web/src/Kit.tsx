// The page of a kit built into gradus, as the interface mockup draws it in draft/mockup/Kit.dc.html
// (DECISIONS.md, entry 36): the way back to the kits, the kit's name, what it is for and its
// description, from the kit's file; its environment — the state of the image of the courses'
// containers on this machine, built or not, as gradus says when the page opens, with no action that
// builds it, and the names of the steps of the image, in order, the versions among them —; its IDE;
// and what the tutor may run — the limit of time of a command, and each command with the flags it
// takes and whether paths may follow them. The words the kit's data does not hold — what the
// environment and the IDE are, and what the table means — are the board's.
import { useEffect, useState } from 'react';

import './kits.css';
import { getEnvironment, getKit, type IDEState, type Kit, KitNotFound } from './api';
import { BackIcon, CheckIcon } from './icons';
import { kitsPath } from './paths';

/** Reads the kit with the id, and the state of the image; by default from gradus's server. */
export type ReadKit = (id: string) => Promise<Kit>;
export type ReadEnvironment = () => Promise<IDEState>;

type State = { kind: 'loading' } | { kind: 'ready'; kit: Kit } | { kind: 'missing' } | { kind: 'failed' };

/** The state of the image as the page shows it: built, not built, or not known, while it is read or when it cannot be. */
type Image = 'built' | 'not-built' | null;

/**
 * The limit of time of a command, in words: whole minutes as minutes, else seconds, each in the
 * form that follows the words that say "at most".
 */
export function limitWords(seconds: number): string {
    const [count, one, many] =
        seconds > 0 && seconds % 60 === 0 ? [seconds / 60, 'минуты', 'минут'] : [seconds, 'секунды', 'секунд'];
    const form = count % 10 === 1 && count % 100 !== 11 ? one : many;
    return `не больше ${count} ${form} на команду`;
}

export function KitPage({
    id,
    readKit = getKit,
    readEnvironment = getEnvironment,
}: {
    id: string;
    readKit?: ReadKit;
    readEnvironment?: ReadEnvironment;
}) {
    const [state, setState] = useState<State>({ kind: 'loading' });
    const [image, setImage] = useState<Image>(null);

    useEffect(() => {
        let current = true;
        readKit(id).then(
            (kit) => current && setState({ kind: 'ready', kit }),
            (error: unknown) => current && setState({ kind: error instanceof KitNotFound ? 'missing' : 'failed' }),
        );
        // Built is the state built; any other, a build under way among them, is not (DECISIONS.md, entry 36).
        readEnvironment().then(
            (environment) => current && setImage(environment.state === 'built' ? 'built' : 'not-built'),
            () => {},
        );
        return () => {
            current = false;
        };
    }, [id, readKit, readEnvironment]);

    return (
        <main className="kit">
            <div className="kit-column">
                <div className="kit-head">
                    <a className="kit-back" href={kitsPath}>
                        <BackIcon />
                        <span>Наборы</span>
                    </a>
                    {state.kind === 'ready' && (
                        <>
                            <h1 className="kit-title">{state.kit.name}</h1>
                            <div className="kit-purpose">{state.kit.purpose}</div>
                        </>
                    )}
                    {state.kind === 'missing' && <p className="kit-note">Набор не найден.</p>}
                    {state.kind === 'failed' && (
                        <p role="alert" className="kit-note">
                            Не удалось открыть набор. Обновите страницу.
                        </p>
                    )}
                </div>
                {state.kind === 'ready' && <KitBody kit={state.kit} image={image} />}
            </div>
        </main>
    );
}

function KitBody({ kit, image }: { kit: Kit; image: Image }) {
    return (
        <>
            <p className="kit-description">{kit.description}</p>
            <div className="kit-row">
                <section aria-label="Среда набора" className="kit-card kit-environment">
                    <div className="kit-card-head">
                        <h2 className="kit-card-title">Среда</h2>
                        {image === 'built' && (
                            <div className="kit-chip">
                                <CheckIcon />
                                <span>Образ собран на этой машине</span>
                            </div>
                        )}
                        {image === 'not-built' && (
                            <div className="kit-chip">
                                <span>Образ ещё не собран</span>
                            </div>
                        )}
                    </div>
                    <p>
                        Образ контейнера курса. gradus собирает его на этой машине из Dockerfile, встроенного в
                        программу, — один раз для всех курсов набора. Собирается образ на странице урока, по вашему
                        действию.
                    </p>
                    <div className="kit-steps">
                        <div className="kit-steps-title">Из чего собран</div>
                        <ol className="kit-steps-list">
                            {kit.steps.map((step, i) => (
                                // biome-ignore lint/suspicious/noArrayIndexKey: the steps are in the Dockerfile's order, and two may share a name
                                <li key={i}>
                                    <span className="kit-step-number">{i + 1}</span>
                                    <span>{step}</span>
                                </li>
                            ))}
                        </ol>
                    </div>
                </section>
                <section aria-label="IDE набора" className="kit-card kit-ide">
                    <h2 className="kit-card-title">IDE</h2>
                    <p>
                        code-server в браузере, с расширением Go, — IDE каждого урока. Она открывается на странице
                        урока, рядом с чатом.
                    </p>
                    <p className="kit-small">Их версии — в шагах среды.</p>
                </section>
            </div>
            <section aria-label="Что запускает тьютор" className="kit-card">
                <h2 className="kit-card-title">Что запускает тьютор</h2>
                <p className="kit-wide">
                    Тьютор запускает в контейнере курса только эти команды, с этими флагами. Другую команду или другой
                    флаг gradus не запустит.
                </p>
                <dl className="kit-facts">
                    <dt>Время</dt>
                    <dd>{limitWords(kit.limitSeconds)}</dd>
                </dl>
                <div className="kit-table-frame">
                    <table className="kit-table">
                        <thead>
                            <tr>
                                <th scope="col">Команда</th>
                                <th scope="col">Флаги</th>
                                <th scope="col">Пути</th>
                            </tr>
                        </thead>
                        <tbody>
                            {kit.commands.map((command, i) => {
                                const words = command.run.join(' ');
                                return (
                                    // biome-ignore lint/suspicious/noArrayIndexKey: the commands are in teacher.yaml's order, and two may share their words
                                    <tr key={i}>
                                        <td className="kit-command">{words}</td>
                                        {command.flags.length > 0 ? (
                                            <td>
                                                <div className="kit-flags">
                                                    {command.flags.map((flag, j) => (
                                                        // biome-ignore lint/suspicious/noArrayIndexKey: the flags are in teacher.yaml's order, and may repeat
                                                        <span key={j} className="kit-flag">
                                                            {flag}
                                                        </span>
                                                    ))}
                                                </div>
                                            </td>
                                        ) : (
                                            <td className="kit-no-flags">нет</td>
                                        )}
                                        <td>{command.paths ? 'можно' : 'нет'}</td>
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
                <p className="kit-small">
                    Флаг, который кончается на «=», берёт значение: -count=1. Пути — папки, файлы и пакеты внутри папки,
                    где запущена команда.
                </p>
            </section>
        </>
    );
}
