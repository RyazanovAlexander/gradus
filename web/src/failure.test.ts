import { describe, expect, it } from 'vitest';

import { CourseElsewhere, ServerError, TutorBusy } from './api';
import { failureOf } from './failure';
import { en } from './text/en';
import { ru } from './text/ru';

describe('failureOf', () => {
    const own = { busy: 'busy', failed: 'failed' };
    it('says in either language that another gradus is using the course, whatever the action', () => {
        const error = new CourseElsewhere(409, 'elsewhere');
        expect(failureOf(error, en, own)).toBe(
            'Another gradus running on this computer is using this course. Go on there, or stop it (Ctrl+C) and try again.',
        );
        expect(failureOf(error, ru, own)).toBe(
            'Этот курс занят другим запущенным gradus. Продолжите там или остановите его (Ctrl+C) и попробуйте ещё раз.',
        );
    });
    it('leaves the tutor still answering, and any other failure, to the words of the action', () => {
        expect(failureOf(new TutorBusy(409, 'busy'), en, own)).toBe('busy');
        expect(failureOf(new ServerError(500, 'disk'), en, own)).toBe('failed');
        expect(failureOf(new TypeError('network'), en, own)).toBe('failed');
    });
});
