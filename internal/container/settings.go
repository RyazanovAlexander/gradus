package container

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"

	"github.com/RyazanovAlexander/gradus/kits"
)

// The settings of a folder in the course's IDE (DECISIONS.md, entry 35, "The settings of a folder").
// code-server opens the course's workspace/ as its folder and reads .vscode/ at its top, whose settings
// are stronger than its user's: some name a program that code-server or an extension of the kit runs
// as the folder or a file opens, with no action of the learner's. Anything that runs in the container
// may write them, and the workspace outlives it. So the container of a kit of code-server has an
// empty tmpfs there, read-only, which no process in it can write, rename, remove or unmount: the IDE
// has the kit's settings and the learner's own changes to its user's. What .vscode/ holds on the
// machine stays there, unseen by the container.

// settingsFolder is the folder of a folder's settings, at the top of the workspace.
const settingsFolder = ".vscode"

// coverSettings are the arguments of `docker run` that cover the settings of the folder, for a kit of
// code-server; none for another, whose web interface does not read them.
func coverSettings(kit kits.Kit) []string {
	if kit.Container.CodeServer == nil {
		return nil
	}
	return []string{"--tmpfs", workspace + "/" + settingsFolder + ":ro,noexec,nosuid,nodev,size=4k,mode=0555"}
}

// namelessProxy are the arguments of `docker run` that keep the address of the IDE out of the environment
// of its terminal and of its extensions, for a kit of code-server; none for another. code-server puts
// VSCODE_PROXY_URI there, where its proxy of ports would be, made in the page from the page's address,
// with the key of the course's IDE in it (DECISIONS.md, entry 46); with this value it is on the same
// origin and has no key. The kits of the binary have that proxy off; in a kit that has it on, the address
// leads nowhere.
func namelessProxy(kit kits.Kit) []string {
	if kit.Container.CodeServer == nil {
		return nil
	}
	return []string{"--env", "VSCODE_PROXY_URI=/proxy/{{port}}/"}
}

// makeSettingsFolder makes the folder the cover is mounted on in the course's workspace, for a kit of
// code-server: one Docker makes there is root's. A link or a file of that name is moved beside it, not
// removed: on a link Docker mounts the cover where it leads, and the link could be put away in the
// container; on a file it does not start.
func makeSettingsFolder(kit kits.Kit, workspacePath string) error {
	if kit.Container.CodeServer == nil {
		return nil
	}
	root, err := os.OpenRoot(workspacePath)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	info, err := root.Lstat(settingsFolder)
	switch {
	case err == nil && info.IsDir():
		return nil
	case err == nil:
		if err := moveAside(root, settingsFolder); err != nil {
			return err
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	return root.Mkdir(settingsFolder, 0o755)
}

// moveAside renames what the root holds by the name to the first free one of name.moved,
// name.moved-2 and on.
func moveAside(root *os.Root, name string) error {
	aside := name + ".moved"
	for n := 2; ; n++ {
		_, err := root.Lstat(aside)
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return fmt.Errorf("%s is in the way of the folder of the IDE's settings: %w", name, err)
		}
		aside = name + ".moved-" + strconv.Itoa(n)
	}
	return root.Rename(name, aside)
}
