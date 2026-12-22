// That gradus could not read the learner's confirmations of their kits, the file kits.json (DECISIONS.md,
// entry 45): none of the kits is confirmed then, and the next confirmation writes the file anew.
import { useText } from './i18n';
import { Said, Warning } from './KitCard';

export function MarksFault({ fault }: { fault: string }) {
    const t = useText();
    return (
        <Warning>
            <Said text={t.ownKit.marksFault} name="kits.json" />
            <div className="kit-warning-reason">
                {t.ownKit.reason} <code className="kit-word">{fault}</code>
            </div>
        </Warning>
    );
}
