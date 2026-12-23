// The words of the interface in English, the language with none chosen (DECISIONS.md, entry 24):
// each screen's apart, and a function where a word takes a value. The Russian ones, ru.ts, have the
// same shape, Text, which the compiler holds them to. The mockup was drawn in Russian; these are
// its words in English.

/** An example of a request on the start screen: what its button says, and the request it puts. */
type Example = { label: string; request: string };

export const en = {
    frame: {
        sections: 'Sections',
        openPanel: 'Open the panel',
        closePanel: 'Close the panel',
        courses: 'My courses',
        kits: 'Kits',
        settings: 'Settings',
    },
    /** Of any action in a course another gradus has taken. */
    elsewhere:
        'Another gradus running on this computer is using this course. Go on there, or stop it (Ctrl+C) and try again.',
    start: {
        title: 'What do you want to learn?',
        fieldLabel: 'What you want to learn and why',
        placeholder: 'Describe what you want to learn and why',
        send: 'Start the course',
        tooLong: 'The request is too long: shorten it.',
        failed: 'Could not create the course. Try again.',
        examples: [
            {
                label: 'Concurrency in Go',
                request: 'Make me a course on concurrency in Go, from the basics to an advanced level.',
            },
            {
                label: 'Go from scratch: write your own HTTP service',
                request: 'I want to learn Go from scratch and write my own HTTP service.',
            },
            {
                label: 'Profiling and speeding up Go code',
                request: 'Teach me to profile Go code and make it faster.',
            },
        ] as [Example, Example, Example],
    },
    courses: {
        title: 'My courses',
        newCourse: 'New course',
        failed: 'Could not load the courses. Reload the page.',
        list: 'Courses',
        broken: 'Could not read the course',
        here: (node: string) => `You are here: “${node}”`,
        finished: (day: string) => `Finish reached · ${day}`,
        nextLesson: 'The next lesson follows the route',
        notBegun: 'You have not started yet',
        goalInChat: 'The goal is being settled in the chat',
        emptyTitle: 'A course is a conversation with the tutor and a route to your goal',
        emptyLine:
            'You say what you want to learn and why. The tutor settles the details in the chat and leads you to the goal in small steps.',
        points: {
            route: 'A route to your goal: the tutor reshapes it by your results and your questions',
            code: 'A little theory, then practice in the IDE at once',
            check: 'Solutions are checked by running them, where that is possible',
            machine: 'The course and its environment run on your machine',
        },
    },
    deletion: {
        actions: (name: string) => `Actions with the course “${name}”`,
        delete: 'Delete',
        title: 'Delete the course?',
        close: 'Close',
        line: (name: string) =>
            `The course “${name}” will be erased from the disk whole: the conversation with the tutor, the route and the code of the lessons. It cannot be brought back.`,
        answering: 'The tutor is answering now: the answer will be interrupted.',
        cancel: 'Cancel',
        deleting: 'Deleting…',
        failed: 'Could not delete the course. Try again.',
    },
    kits: {
        title: 'Kits',
        line: 'A kit is a ready environment for a subject: its tools, its IDE and the tutor’s settings. The tutor builds a course for your goal on top of a kit.',
        failed: 'Could not load the kits. Reload the page.',
        list: 'Kits',
        categories: 'Categories of the kits',
        all: 'All',
        own: 'Custom',
        create: 'Create a kit',
        createRequest: 'Create a new kit and a course on it. I want to learn ',
        // How the example of a kit of the learner's own ended, on its tile, if it did not pass.
        exampleFailed: 'Its example failed',
        noStart: 'Its container did not start',
        unread: 'gradus cannot read this kit. Its page says why.',
        folderFault:
            'gradus could not read {}, the folder of your kits. Until it can, they are not in the list: the IDE of the courses on them does not start, and the tutor runs no commands.',
    },
    kit: {
        back: 'Kits',
        missing: 'Kit not found.',
        failed: 'Could not open the kit. Reload the page.',
        limit: (seconds: number) =>
            seconds > 0 && seconds % 60 === 0
                ? `at most ${seconds / 60} ${seconds === 60 ? 'minute' : 'minutes'}`
                : `at most ${seconds} ${seconds === 1 ? 'second' : 'seconds'}`,
        environmentLabel: 'The kit’s environment',
        environment: 'Environment',
        environmentFrame: 'The description of the kit’s environment',
        environmentLine:
            'gradus builds the image of a course’s container on this machine: once for all the courses of the kit, on the lesson’s page, when you choose to.',
        runsLabel: 'What the tutor runs',
        runs: 'What the tutor runs',
        runsLine:
            'In the course’s container the tutor runs these commands alone, with these flags alone. gradus will not run another command or another flag.',
        optional: 'may be left out',
        withValue: 'with a value:',
        paths: 'paths',
        pathsMean: 'folders, files and packages inside the folder the command runs in',
        built: 'The image is built on this machine',
        notBuilt: 'The image is not built yet',
        pathsArgument: '[paths…]',
        onlyReads: '# only reads',
        eachRuns: (limit: string) => `# each in the course’s container, with no network, ${limit}`,
        courses: 'Courses with this kit',
        coursesLine: 'Examples of requests. The tutor will clarify the goal in the chat and build a route for you.',
        examples: 'Examples of courses',
        topics: 'Topics',
        start: 'Start the course',
        quoted: (request: string) => `“${request}”`,
    },
    // A kit of the learner's own (DECISIONS.md, entry 45). In a text with {}, it is the name of a folder or
    // of a file, which is drawn as code.
    ownKit: {
        own: 'Custom',
        waits: 'Waits to be confirmed',
        unread: 'Cannot be read',
        label: 'The confirmation of the kit',
        title: 'Check the kit',
        lead: 'The kit is in the folder {}. Until you confirm it, gradus does not build it, run it or tell the tutor about it.',
        changed: 'The kit has changed since you confirmed it',
        edited: 'Changed',
        added: 'New',
        removed: 'Removed',
        commands: 'What the tutor will be able to run',
        noCommands: 'The tutor runs nothing: the kit has no commands.',
        build: 'What the build downloads',
        says: 'This is what the kit itself says.',
        noHosts: 'The kit does not say what its build downloads, or from where.',
        noDownloads: 'The kit says that its build downloads nothing.',
        boundary: 'The container’s boundary',
        boundaryText:
            'The lesson’s code and the tutor’s commands run in a container, with no network and no administrator’s rights. Of your files it sees only the folder of the course’s code.',
        widened: 'The kit asks for more than usual:',
        warn: 'The build runs the kit’s Dockerfile with access to the internet and to your local network.',
        warnNamed: 'The addresses are those the kit names; gradus does not check them.',
        warnUnsaid: 'The kit does not say where it downloads from.',
        warnNothing: 'The kit says that it downloads nothing, but gradus does not check that.',
        files: 'The kit’s files',
        fileNew: 'new',
        fileChanged: 'changed',
        fileUnseen: 'unseen characters',
        fileNotText: 'not text',
        unseenNote:
            'The file has characters that are not seen: the text may read otherwise than it is written. They are shown by their codes.',
        size: (bytes: number) => (bytes < 1024 ? `${bytes} B` : `${(bytes / 1024).toFixed(1)} KB`),
        confirm: 'Confirm and build',
        confirmNote: 'These very files are confirmed. If any of them changes, gradus will ask again.',
        confirmFailed: 'Could not confirm the kit. Try again.',
        stale: 'The kit’s files changed while you were reading. The card is up to date: look at it again.',
        marksFault:
            'gradus could not read {}, the file of your confirmations. Until it can, none of your kits is confirmed. The next confirmation writes the file anew, and the other kits will have to be confirmed again.',
        reason: 'The reason:',
        unreadTitle: 'gradus cannot read the kit',
        unreadText: 'Correct the file in the folder {} and come back to this page: the kit is read anew.',
        environmentLine:
            'gradus builds the image of a course’s container on this machine: once for all the courses of the kit, when you choose to.',
        building: 'The image is building',
        buildFailed: 'The image did not build',
        buildingNote: 'The build goes on without this page. You may close it.',
        noDocker:
            'The kit is confirmed, but it cannot be built yet: gradus did not find Docker on this machine, or its service does not answer.',
        checkFailed: 'Could not check. Try again.',
    },
    // The card of a draft of a kit in the chat (DECISIONS.md, entry 45), beside the words of ownKit. In a text
    // with {}, it is the name of a folder, which is drawn as code.
    chatKit: {
        kit: 'Kit',
        marks: { waits: 'waits to be confirmed', confirmed: 'confirmed', replaced: 'replaced', stale: 'out of date' },
        lead: 'The tutor wrote this kit. Until you confirm it, gradus does not build it or run it.',
        newVersion: 'A new version of a kit you confirmed',
        newVersionNote:
            'All the courses on this kit will get it. The earlier version is kept until the image of the new one is built.',
        overFiles: 'It will replace the folder {}, whose files you have not confirmed',
        overFilesNote: 'These files will not be lost: once the image is built, gradus will move them to {}.',
        moreFiles: (n: number) => `${n} more ${n === 1 ? 'file' : 'files'}`,
        filesFailed: 'Could not read the kit’s files, so it cannot be confirmed yet. Reload the page.',
        amend: 'Ask for a change',
        busy: 'The kit cannot be confirmed now: the tutor is still answering.',
        replaced: 'The tutor has shown this kit once more. The latest card is the one to confirm.',
        stale: 'This card can no longer be confirmed.',
        staleText: 'The draft, or the kit it replaces, has changed since. Ask the tutor to show the kit again.',
        again: 'Ask to show it again',
        built: 'The image is built',
        stateFailed: 'Could not learn whether the image is built.',
        gone: 'The kit is gone',
    },
    // The example of a kit of the learner's own (DECISIONS.md, entry 45), on the card of the chat and on the
    // kit's page: a kit of no command has its container started in its place. The words of an image built
    // are said in one line with those of an example passed.
    kitCheck: {
        running: 'gradus is checking the kit: it runs its example.',
        containerRunning: 'gradus is checking the kit: it starts its container.',
        builtPassed: 'Image built, the kit’s example passed',
        builtStarts: 'Image built, the kit’s container starts',
        builtHerePassed: 'The image is built on this machine, the kit’s example passed',
        builtHereStarts: 'The image is built on this machine, the kit’s container starts',
        failed: 'The kit’s example failed',
        exited: (code: number) => `Its command exited with code ${code}.`,
        lastLines: 'The last lines of its output:',
        harmless: 'Courses go on all the same, and the mistake may be in the example itself.',
        timeout: (seconds: number) => {
            const [count, one, many] =
                seconds % 60 === 0 ? [seconds / 60, 'minute', 'minutes'] : [seconds, 'second', 'seconds'];
            return `The kit’s example did not finish in ${count} ${count === 1 ? one : many}`;
        },
        stopped: 'gradus stopped its command. The computer may have been busy: check again.',
        noStart: 'The kit’s container did not start',
        noIDE: 'Until it does, the IDE of courses on this kit will not open.',
        tellInCourse: 'If the kit is the cause, show these lines to the tutor in the chat of a course on this kit.',
        outputGone: 'Check again to see its output.',
        unchecked: 'The kit’s example has not been checked yet.',
        containerUnchecked: 'The kit’s container has not been checked yet.',
        check: 'Check',
        unknown: 'The kit could not be checked.',
    },
    // The menu and the dialog that delete a kit of the learner's own (DECISIONS.md, entry 45): {} is where a
    // folder is named.
    kitDeletion: {
        actions: (name: string) => `Actions with the kit “${name}”`,
        title: 'Delete the kit?',
        line: (name: string) =>
            `The kit “${name}” will be erased whole: the folder {} with all its files and, in Docker, its image and cache. It cannot be brought back.`,
        // Of a kit Docker holds nothing of.
        lineOfFolder: (name: string) =>
            `The kit “${name}” will be erased whole: the folder {} with all its files. It cannot be brought back.`,
        kept: 'The files gradus kept in {} go with it: you never confirmed them.',
        building: 'Its image is being built now: the build will be interrupted.',
        courses: 'Courses on this kit:',
        more: (n: number) => `and ${n} more ${n === 1 ? 'course' : 'courses'}`,
        coursesStay:
            'The courses themselves stay: their conversations, routes and code of the lessons are safe. But their IDE will close, and the tutor cannot run commands until you agree with it in the chat on a goal with another kit.',
        cancel: 'Cancel',
        deleting: 'Deleting…',
        failed: 'Could not delete the kit. Try again.',
        // What goes with the kit could not be read: nothing is deleted yet.
        unread: 'Could not find out what goes with the kit. Try again.',
        // The kit deleted, and Docker silent, or refusing.
        deleted: 'The kit is deleted',
        silent: 'The kit’s folder is erased. But Docker did not answer, so the kit’s image and cache may still be in it:',
        refused: 'The kit’s folder is erased. But Docker did not remove everything, and this is still in it:',
        silentNext: 'gradus will remove them itself at its next start, if Docker answers.',
        refusedNext: 'gradus will try again at its next start.',
        close: 'Close',
        again: 'Try again',
        leftFailed: 'Could not remove the rest. Try again.',
    },
    // What the learner does about a failure of a kit of their own: gives it to the tutor, or puts the
    // earlier version of the kit back (DECISIONS.md, entry 45).
    kitFailure: {
        buildNote:
            'The cause may be in the kit’s Dockerfile. The tutor will get the step, the exit code and the end of the output, mend the kit and show a new card. If one of the addresses did not answer, build it again: Docker kept the steps that passed.',
        exampleNote: 'The tutor will get the code and the end of the output, mend the kit and show a new card.',
        timeoutNote: 'The tutor will get the end of the output, mend the kit and show a new card.',
        given: 'The tutor has this failure. The mended kit will come to the chat as a new card, and you will need to confirm it.',
        give: 'Give it to the tutor',
        busy: 'It cannot be given now: the tutor is still answering.',
        giveFailed: 'The failure could not be given. Try again.',
        putBack: 'Put the earlier version back',
        putBackAsk: 'Put the earlier version back?',
        putBackText:
            'The earlier version of the kit comes back, and it need not be built. The one that did not build will be deleted.',
        putBackDo: 'Put it back',
        cancel: 'Cancel',
        putBackFailed: 'The earlier version could not be put back. Try again.',
        returned: 'The earlier version is back in place, and the failed one is deleted.',
        crashed:
            'The lesson’s code is safe: the saved files are in the course’s folder. The container did not start when the kit was checked either.',
        crashedNote:
            'The tutor will get the code and the end of the output, mend the kit and show a new card in the chat.',
    },
    // What a kit's wider boundary opens (DECISIONS.md, entry 44), in gradus's own words, one sentence
    // for each name of the short list: on the kit's page, under the sentence on the image, and on
    // the card of the build of its image, after the words on the boundary.
    widen: {
        namespaces:
            'Inside the container you can make networks of your own: interfaces, bridges, delays and losses, traffic capture, filter rules. The container still has no network to the outside.',
        tun: 'Inside your networks you can make TUN and TAP devices.',
        aslr: 'A program inside the container can turn off the randomization of its own addresses in memory, ASLR, as ThreadSanitizer, MemorySanitizer and the gdb debugger do.',
        perf: 'A program inside the container can count the hardware events of the processes of the container — cycles, instructions, cache misses — as perf does. The counters of the whole machine and of the programs outside the container stay out of its reach.',
    },
    code: {
        showInIDE: 'Show in the IDE',
        copy: 'Copy the code',
        copied: 'Copied',
        selected: (keys: string) => `Selected — ${keys}`,
    },
    picture: {
        drawing: 'Drawing the diagram…',
        name: 'Diagram',
    },
    chat: {
        amend: 'Change in the goal: ',
        notReady: 'Not ready for the finish yet: ',
        amendKit: 'Change in the kit: ',
        showKit: 'Show the kit once more. ',
        route: 'Route',
        missing: 'Course not found.',
        failed: 'Could not open the course. Reload the page.',
        busy: 'The tutor is still answering: write when it has finished.',
        tooLong: 'The message is too long: shorten it.',
        sendFailed: 'Could not send the message. Try again.',
        writing: 'The tutor is writing…',
        kitting: 'The tutor is working on a kit…',
        fresh: 'New',
        lost: 'The connection to gradus is lost. Reload the page.',
        fieldLabel: 'A message to the tutor',
        placeholder: 'Write to the tutor',
        send: 'Send',
        panelWidth: 'The panel’s width',
    },
    widgets: {
        several: 'You may choose several',
        busy: 'The tutor is still answering: send when it has finished.',
        tooLong: 'The answer is too long: shorten it.',
        sendFailed: 'Could not send the answers. Try again.',
        sent: 'Answers sent',
        change: 'Change the answers',
        submit: 'Send the answers',
        cancel: 'Cancel',
        answer: 'Your answer',
        goalMarks: { draft: 'draft', confirmed: 'confirmed', replaced: 'replaced' },
        page: 'The lesson’s page',
        openPage: 'Open',
        goalBusy: 'The goal cannot be confirmed now: the tutor is still answering or has proposed another.',
        goalFailed: 'Could not confirm the goal. Try again.',
        goalTitle: 'The course’s goal',
        subject: 'Subject',
        why: 'Why',
        term: 'Term and time',
        kit: 'Kit',
        goalFinish: 'Finish: what you will be able to do',
        confirmGoal: 'Confirm and build the route',
        amend: 'Change',
        goalNote: 'The goal may change along the course, as the route does.',
        ends: { passed: 'Lesson · passed', skipped: 'Lesson · skipped', closed: 'Lesson · closed' },
        lesson: 'Lesson',
        openMark: 'Lesson · current node',
        theory: 'Theory',
        task: 'Task',
        about: 'About the lesson',
        steps: "The lesson's tasks",
        check: 'Check',
        skip: 'Skip',
        checking: 'The tutor is checking the solution…',
        checkBusy:
            'The solution cannot be handed in now: the tutor is still answering, the lesson is closed or moved on to another task, or its folder cannot be read.',
        checkFailed: 'Could not hand in the solution. Try again.',
        skipBusy:
            'It cannot be skipped now: the tutor is still answering, or the lesson is closed or moved on to another task.',
        skipFailed: 'Could not skip it. Try again.',
        verdict: 'Verdict',
        onTask: (task: number, of: number) => `task ${task} of ${of}`,
        byRun: 'checked by a run',
        byEye: 'by eye',
        right: 'Right',
        wrong: 'Wrong',
        runs: 'Runs',
        finishFailed: 'Could not confirm the finish. Try again.',
        finishReplaced: 'This proposal is replaced already: the tutor proposed the finish later.',
        finishConfirmed: 'The finish is confirmed already.',
        finishBeforeGoal: 'This proposal was about the former goal: a new one was confirmed after it.',
        finishBusy: 'The finish cannot be confirmed now: the tutor is still answering.',
        finishMarks: { proposed: 'proposal', reached: 'reached', replaced: 'replaced' },
        unproven: 'Not proven by doing',
        finishTitle: 'The course’s finish',
        confirmFinish: 'Confirm the finish',
        notReady: 'Not ready yet',
        finishNote: 'After the finish the course stays open: you may go over topics, ask and set a new goal.',
        reached: (at: string) => `Finish reached ${at}`,
    },
    course: {
        back: 'My courses',
        goal: (why: string) => `Goal: ${why}`,
        chat: 'Chat with the tutor',
        missing: 'Course not found.',
        failed: 'Could not open the course. Reload the page.',
        finishLabel: 'The course’s finish',
        reached: (date: string) => `Finish reached · ${date}`,
        able: 'What you can do',
        open: 'The course stays open: you may go over topics or set a new goal in the chat with the tutor.',
        busy: 'The tutor is still answering in the chat: press when it has finished.',
        askFailed: 'Could not ask for a lesson. Try again.',
        stoppedAt: 'You stopped at the lesson',
        inWork: (task: string) => `Task in progress: ${task}`,
        closed: 'The lesson is closed',
        next: 'The next lesson',
        tutorChooses: 'The tutor will choose it by the route',
        notBegun: 'You have not started yet',
        first: 'The first lesson',
        lessonLabel: 'The current lesson',
        continue: 'Continue the lesson',
    },
    route: {
        said: {
            current: 'you are here',
            proven: 'proven by doing',
            judged: 'judged by eye',
            said: 'by your word, not checked',
            added: 'added',
            area: 'large topic',
            ahead: '',
        },
        legend: {
            proven: 'proven by doing',
            judged: 'judged by eye',
            said: 'by your word, not checked',
            current: 'current',
            ahead: 'not begun',
            added: 'added by a question or a gap',
            area: 'large topic',
        },
        label: 'The course’s route',
        title: 'Route',
        finish: 'Finish',
        finishWhat: 'what you will be able to do',
    },
    graph: {
        link: (from: { title: string; area: boolean }, to: { title: string; area: boolean } | null, added: boolean) =>
            `From the ${from.area ? 'topic' : 'node'} “${from.title}” to ${
                to === null
                    ? 'the finish'
                    : added
                      ? `the node “${to.title}” added from it`
                      : `the ${to.area ? 'topic' : 'node'} “${to.title}”`
            }`,
        counts: (c: { proven: number; judged: number; said: number; ahead: number; areas: number }) => {
            const parts = [
                c.ahead > 0 ? `${c.ahead} ${c.ahead === 1 ? 'node' : 'nodes'}` : '',
                c.areas > 0 ? `${c.areas} ${c.areas === 1 ? 'large topic' : 'large topics'}` : '',
            ].filter((part) => part !== '');
            const eye = c.judged > 0 ? ` · judged by eye: ${c.judged}` : '';
            const line = `Proven by doing: ${c.proven}${eye} · by your word: ${c.said}`;
            return parts.length === 0 ? line : `${line} · ahead: ${parts.join(' and ')}`;
        },
    },
    finish: {
        states: {
            judged: 'judged by eye',
            said: 'by your word',
            ahead: 'not begun',
            added: 'not begun',
            area: 'large topic',
        },
        locale: 'en-GB',
    },
    tasks: {
        taskOf: (task: number, of: number) => `Task ${task} of ${of}`,
        later: (n: number) => `${n} more ${n === 1 ? 'task' : 'tasks'}`,
        mark: 'Lesson · current node',
        task: 'Task',
        about: 'About the lesson',
        steps: "The lesson's tasks",
        done: 'Done',
        skipped: 'Skipped',
        check: 'Check',
        skip: 'Skip',
        checking: 'The tutor is checking the solution…',
    },
    lesson: {
        busy: 'The tutor is still answering: press when it has finished.',
        askFailed: 'Could not ask for a lesson. Try again.',
        back: 'To the course’s page',
        areas: 'The lesson’s areas',
        lesson: 'Lesson',
        page: 'Page',
        pageLabel: 'The lesson’s page',
        pages: 'The lesson’s pages',
        tasks: 'Tasks',
        chat: 'Chat',
        unread: (n: number) => `Chat, new answers: ${n}`,
        hidePanel: 'Hide the panel',
        showPanel: 'Show the panel',
        missing: 'Course not found.',
        failed: 'Could not open the course. Reload the page.',
        mark: 'Lesson · current node',
        opening: 'The tutor, on opening the lesson',
        preparing: 'The tutor is preparing the lesson…',
        notOpen: 'The lesson is not open',
        tutorChooses: 'The tutor will choose the next lesson by the route.',
        continue: 'Continue the lesson',
        panel: 'The lesson’s panel',
        notOpenShort: 'The lesson is not open.',
        chatLabel: 'Chat with the tutor',
        whole: 'The whole conversation',
        tokens: (n: string) => `The lesson’s tokens: ${n}`,
        tokensOpening: 'Opening the lesson',
        tokensChat: (n: number) => (n === 0 ? 'Chat' : `Chat, ${n} ${n === 1 ? 'answer' : 'answers'}`),
        tokensChecks: (n: number) => (n === 0 ? 'Checks' : `Checks, ${n}`),
        tokensSkips: (n: number) => `Skips, ${n}`,
        tokensTotal: 'In all',
        tokensCache: (n: string) => `Read from the cache: ${n}, not in the sum`,
        tokensUnknown: (n: number) => `With no count: ${n} ${n === 1 ? 'call' : 'calls'}`,
        locale: 'en-US',
    },
    ide: {
        startFailed: 'Could not start the IDE. Try again.',
        buildFailed: 'Could not begin the build. Try again.',
        label: 'The lesson’s IDE',
        environment: 'The course’s environment',
        chatWorks: 'The chat with the tutor works without the IDE too.',
        checkAgain: 'Check again',
        noDocker: 'Docker is needed',
        noDockerText:
            'The lesson’s IDE and the tutor’s checks run in the course’s container, and Docker runs the container. gradus did not find Docker on this machine, or its service does not answer.',
        noDockerDo: 'Install Docker and start its service. A command in the terminal shows whether it works:',
        podman: 'Podman is here in place of Docker',
        podmanText:
            'Podman stands behind the docker command on this machine. The lesson’s IDE and the tutor’s checks run in the course’s container, and gradus runs it in Docker alone.',
        podmanDo: 'Install Docker and start its service. The docker command itself shows what stands behind it:',
        rootless: 'Docker runs without root',
        rootlessText:
            'Docker on this machine runs without root (rootless). The programs of a container get another user’s number in it and cannot write files in the course’s folder, so gradus does not start the course’s container.',
        rootlessDo:
            'Start the service of ordinary Docker and switch to it by the command below. If the variable DOCKER_HOST chooses Docker, remove it and start gradus again.',
        noLimits: 'Docker does not limit containers',
        noLimitsOf: {
            memory: {
                text: 'Docker on this machine cannot limit the memory of a container. Without that limit',
                controllers:
                    'Docker sets its limits through cgroups, and the memory controller is not available to it here.',
            },
            pids: {
                text: 'Docker on this machine cannot limit the number of processes in a container. Without that limit',
                controllers:
                    'Docker sets its limits through cgroups, and the pids controller is not available to it here.',
            },
            both: {
                text: 'Docker on this machine can limit neither the memory of a container nor the number of processes in it. Without these limits',
                controllers:
                    'Docker sets its limits through cgroups, and the memory and pids controllers are not available to it here.',
            },
        },
        noLimitsText:
            'a program of the lesson that runs away would take the whole machine, so gradus does not start the course’s container.',
        noLimitsDo: 'A command in the terminal shows the lines on cgroups and the warnings:',
        noSwapLimit:
            'Docker on this machine does not limit swap: a program short of memory in the container will use it and may slow the whole machine.',
        noAccess: 'No access to Docker',
        noAccessText: 'Docker is on this machine, but gradus cannot reach it: your user is not in the group',
        noAccessDo: 'Add yourself to the group, sign in to the system again and start gradus again:',
        noAccessNote:
            'The group docker gives administrator’s rights on this machine, as it does to any user of Docker.',
        notBuilt: 'Build the course’s environment',
        notBuiltKit:
            'The course’s environment is the container of its kit: the lesson’s code and the tutor’s checks run in it.',
        notBuiltText:
            'While the course goes on, the container has no network, and of your files it sees only the folder of the course’s code.',
        facts: {
            build: 'Build',
            buildValue: 'once on this machine, for all the courses of the kit; again when the kit changes',
            time: 'Time',
            download: 'Download',
            disk: 'On disk',
        },
        hosts: 'Where it is downloaded from',
        hostsNote:
            'Everything is of exact versions and checked by checksums and signatures. Only programs are downloaded; your data goes nowhere.',
        build: 'Build the environment',
        buildingNote: 'While the environment builds, the chat and the lesson’s card work.',
        building: 'The environment is building',
        buildingText:
            'The build runs once. While it runs, you may read the lesson and ask the tutor in the chat; the IDE opens by itself when the environment is ready.',
        failed: 'The environment did not build',
        failedText:
            'Most often the cause is the network: one of the addresses did not answer. Docker kept the steps that passed, and a new build begins from the one this one stopped at.',
        buildAgain: 'Build again',
        fallen: 'The IDE stopped',
        fallenText:
            'The lesson’s code is safe: the files saved are in the course’s folder. Changes not saved in open tabs may be lost.',
        fallenOther: 'The course’s container stopped',
        fallenOtherText: 'The lesson’s code is safe: its files are in the course’s folder.',
        restart: 'Restart',
        starting: 'The IDE is starting',
        startingText: 'Starting the course’s container and code-server in it. It usually takes a few seconds.',
        startingOtherText:
            'Starting the course’s container and the kit’s web interface in it. It usually takes a few seconds.',
        tryAgain: 'Try again',
        opens: 'Will open',
        // Of a kit gradus may not use now: {} is where the kit is named.
        kitWaits: 'The course’s kit waits to be confirmed',
        kitWaitsText:
            'The kit {} is not confirmed now, most often because its files have changed. Until you confirm it, the IDE does not start and the tutor runs no commands.',
        kitUnreadable: 'The course’s kit cannot be read',
        kitUnreadableText:
            'gradus cannot read the kit {}. Its page says why. Once the kit can be read, the course goes on.',
        kitGone: 'The course’s kit is gone',
        kitGoneText:
            'The folder {} is not among your kits. Put it back, and the course goes on. Or ask the tutor in the chat to revise the goal: it will choose another kit.',
        kitAbsentText:
            'This version of gradus has no kit {}. Run one that has it, and the course goes on. Or ask the tutor in the chat to revise the goal: it will choose another kit.',
        openKit: 'Open the kit',
        openKits: 'Open the kits',
        newTab: 'Opens in a new tab',
        codeSafe:
            'The chat with the tutor works without the IDE too. The lesson’s code is safe: its files are in the course’s folder.',
        livesOn: 'The IDE runs on the version confirmed earlier, and the tutor runs no commands for now.',
        began: 'The build began',
        progress: 'The build of the environment',
        output: 'The build’s output',
        step: (n: number, of: number) => `Step ${n} of ${of}`,
        buildFailedAt: 'The build failed:',
        buildFailedPlain: 'The build failed.',
        stoppedAt: (n: number, of: number) => `The build stopped at step ${n} of ${of}.`,
        lastLines: 'The last lines of its output:',
        exited: (code: number) => `The course’s container ended unexpectedly, with exit code ${code}.`,
        notStarted: 'The course’s container did not start.',
        // Docker's snap, and any docker kept from the folder of temporary files.
        profileUnseen:
            'Docker does not see the temporary folder through which gradus gives it the container’s settings. It is so with Docker installed as a snap.',
        profileUnseenDo:
            'Stop gradus and start it with a temporary folder in your home folder whose name does not begin with a dot. Or install Docker from Docker’s own packages.',
    },
    conversation: {
        killed: 'stopped at the time limit',
        exit: (code: number) => `exit code ${code}`,
        advice: {
            'not-found':
                'The provider’s program is not installed. Install it, sign in to it and write to the tutor again.',
            'not-signed-in':
                'You are not signed in to the provider’s program. Start it, sign in by its own way and write to the tutor again.',
            'too-old': 'The provider’s program is out of date. Update it and write to the tutor again.',
            locked: 'The call was stopped: the provider’s program showed the model more than gradus’s tools. Check its plugins and the machine’s settings, or update gradus.',
            turns: 'The tutor ran out of turns before it finished. What it did is saved: write “Go on”, and it goes on.',
            timeout: 'The tutor did not finish in the time given. What it did is saved: write “Go on”, and it goes on.',
            unauthorized:
                'The provider did not accept the key. Set the key in GRADUS_API_KEY or check the one set, and restart gradus.',
            'rate-limited':
                'The provider limits how often it is called. Wait, or check the account’s quota, and write to the tutor again.',
            unreachable:
                'The provider’s server cannot be reached. Start it or check -base-url, and write to the tutor again.',
            stopped: 'gradus stopped while the tutor was answering. Start gradus and write to the tutor again.',
            interrupted:
                'The answer was interrupted: you were deleting the course, but it could not be deleted. Write to the tutor again.',
        } as Record<string, string>,
        drafted: {
            turns: 'The tutor ran out of turns before it finished, but the draft of the kit is saved. Write “Go on”, and it goes on from this draft.',
            timeout:
                'The tutor did not finish in the time given, but the draft of the kit is saved. Write “Go on”, and it goes on from this draft.',
        } as Record<string, string>,
        failed: 'The call failed. Write to the tutor again; if that fails too, the cause is below.',
        windows: { five_hour: '5 hours', seven_day: 'Week' } as Record<string, string>,
        locale: 'en-GB',
        resetsToday: (time: string) => `Resets at ${time}`,
        resetsOn: (day: string, time: string) => `Resets ${day} at ${time}`,
        exhausted: 'Limit reached',
        limit: 'limit',
        subscription: 'Subscription',
        share: (what: string) => `Subscription: ${what}`,
    },
    settings: {
        title: 'Settings',
        failed: 'Could not load the settings. Reload the page.',
        model: 'Model',
        saved: 'Saved',
        through: 'What the tutor calls the model through',
        tiles: {
            'claude-code': { name: 'Claude Code', about: 'Your Claude Code, on your subscription' },
            codex: { name: 'Codex', about: 'Your Codex, on your subscription' },
            openai: { name: 'OpenAI API', about: 'OpenAI, OpenRouter, Ollama, llama.cpp' },
            anthropic: { name: 'Anthropic API', about: 'Anthropic or Ollama' },
        },
        placeholders: {
            'claude-code': 'Claude Code’s default model',
            codex: 'the model’s name at OpenAI',
            openai: 'the model’s name at the provider',
            anthropic: 'the model’s name at the provider',
        },
        modelField: 'Model',
        baseURL: 'API address',
        apiOnly: 'for an API only',
        noModel: (provider: string) =>
            `Give a model: ${provider} cannot be called without one, and the choice is not saved.`,
        refused: (why: string) => `Not saved: ${why}`,
        saveFailed: 'Could not save. Try again.',
        hint: (claudeCode: boolean) =>
            `${claudeCode ? 'Empty: Claude Code’s default model. ' : ''}A new choice applies from the tutor’s next answer.`,
        key: 'The key comes from the variable GRADUS_API_KEY',
        noKey: 'Requests go without a key: GRADUS_API_KEY is not set, or is kept for the API gradus started with',
        language: 'Language',
        languageLegend: 'The language of the interface',
        languageFailed: 'Could not save the language. Try again.',
        theme: 'Theme',
        themeLegend: 'The theme of the interface',
        themes: { dark: 'Dark', light: 'Light' },
        themeHint: 'The lesson’s IDE and the code in the chat take it too.',
        themeFailed: 'Could not save the theme. Try again.',
    },
};

/** The words of the interface, as each language has them. */
export type Text = typeof en;
