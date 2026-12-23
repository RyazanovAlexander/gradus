// What a screen says when an action in a course failed: the words that hold whatever the action is, and
// else the screen's own.
import { CourseElsewhere, TutorBusy } from './api';
import type { Text } from './i18n';

/**
 * What is said of the failure of an action in a course: that another gradus is using the course; that the
 * tutor is still answering, `busy`; or, of any other, `failed`.
 */
export function failureOf(error: unknown, t: Text, { busy, failed }: { busy: string; failed: string }): string {
    if (error instanceof CourseElsewhere) {
        return t.elsewhere;
    }
    return error instanceof TutorBusy ? busy : failed;
}
