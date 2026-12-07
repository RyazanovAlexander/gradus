// The interface of gradus: the frame of the screens, with the rail and its panel, around a shell
// that says it was built, in the place of the start screen, which comes into it next.
import { Frame } from './Frame';

export function App() {
    return (
        <Frame>
            <main>
                <h1>gradus</h1>
                <p>Интерфейс собран. Здесь будет начальный экран.</p>
            </main>
        </Frame>
    );
}
