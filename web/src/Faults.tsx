// That gradus could not read what it keeps of the learner's own kits (DECISIONS.md, entry 45), in the look
// of a warning, with the reason, in English.
import { useText } from './i18n';
import { Said, Warning } from './KitCard';

/** The confirmations, the file kits.json: none of the kits is confirmed, and the next confirmation writes it anew. */
export function MarksFault({ fault }: { fault: string }) {
    return <Fault text={useText().ownKit.marksFault} name="kits.json" fault={fault} />;
}

/** The folder of the kits, kits/ of the folder of courses: none of them can be shown. */
export function FolderFault({ fault }: { fault: string }) {
    return <Fault text={useText().kits.folderFault} name="kits" fault={fault} />;
}

function Fault({ text, name, fault }: { text: string; name: string; fault: string }) {
    const t = useText();
    return (
        <Warning>
            <Said text={text} name={name} />
            <div className="kit-warning-reason">
                {t.ownKit.reason} <code className="kit-word">{fault}</code>
            </div>
        </Warning>
    );
}
