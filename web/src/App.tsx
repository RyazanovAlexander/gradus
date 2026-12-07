// The interface of gradus: the frame of the screens, with the rail and its panel, around the start
// screen, the only screen so far.
import { Frame } from './Frame';
import { Start } from './Start';

export function App() {
    return (
        <Frame>
            <Start />
        </Frame>
    );
}
