package image

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/kits"
)

// What an earlier version of gradus built for the learner, and no version builds any more, leaves
// once a build of the kit's image ends well (DECISIONS.md, entry 41): the images of gradus's own
// name and label for the learner's uid and the kit whose tag is not the one built — another hash of
// the kit's files —, those of the same uid from before the kits, whose tag names no kit, and the
// volume of the cache of the uid alone, which preceded a volume for each kit. gradus says in its
// log what it removed and what it kept.
//
// An image is removed by its tag alone, never by its id and never forced: a tag of another name on
// the same image, the learner's own, keeps it, and Docker refuses to remove the last tag of an image
// a container was made of. Before that, an image any container was made of, running or stopped, is
// kept whole, with its tags.

// removeTimeout is how long the removal of an image, or of the volume, may take: Docker frees the
// layers no other image shares before it answers.
const removeTimeout = time.Minute

// legacyCacheVolume is the volume of the cache that versions of gradus before the kits gave a uid,
// one for all its courses (DECISIONS.md, entry 35).
func legacyCacheVolume(uid int) string {
	return "gradus-cache-" + strconv.Itoa(uid)
}

// earlierTags are the shapes of the tags of the earlier images of the kit for the uid: <uid>-<any
// gid>-<kit>-<12 hex digits>, the kit's of another hash; and <uid>-<any gid>-<12 hex digits>, of no
// kit, from before the kits. A kit's id begins with a letter, so the two never meet, and the hash is
// last, so the tag of another kit whose id begins with this one's is not this kit's.
func earlierTags(uid int, kit kits.Kit) (ofKit, ofNoKit *regexp.Regexp) {
	prefix := "^" + strconv.Itoa(uid) + "-[0-9]+-"
	hash := "[0-9a-f]{" + strconv.Itoa(hashLength) + "}$"
	return regexp.MustCompile(prefix + regexp.QuoteMeta(inDocker(kit)) + "-" + hash), regexp.MustCompile(prefix + hash)
}

// prune removes the images of the kit's earlier versions for the uid, those of no kit, and the
// volume of the cache of the uid alone, and says so in the log. It runs after a build that ended
// with the image in Docker, once no earlier version may be put back (Config.Built), and stops with
// gradus. Once another version of the kit was asked for after
// this one, it removes nothing: this version is then replaced (DECISIONS.md, entry 45), by a newer one
// or by an earlier one put back, whose image would leave as another version's. What the build of the
// version replaced made stays until the next build that ends well.
func (b *Builder) prune() {
	if !b.shared.current(b) {
		return
	}
	images, err := b.earlier()
	if b.ctx.Err() != nil {
		return
	}
	if err != nil {
		b.logf("gradus: the images of earlier versions of the kit %s were not looked for: %s", b.kit.ID, oneLine(err))
	}
	for _, image := range images {
		// The image of the version that replaced this one meanwhile may be among them.
		if b.ctx.Err() != nil || !b.shared.current(b) {
			return
		}
		b.removeImage(image)
	}
	if b.ctx.Err() != nil {
		return
	}
	b.removeVolume(legacyCacheVolume(b.uid))
}

// earlier are the tags of the images of earlier versions, gradus's name and label, of the kit or of
// none, for the uid: every one but those of the files built, for any gid.
func (b *Builder) earlier() ([]string, error) {
	ofKit, ofNoKit := earlierTags(b.uid, b.kit)
	// The image of these files for another gid of the uid is of this version, not an earlier one.
	current := "-" + b.tag[len(b.tag)-hashLength:]
	return images(b.ctx, b.cli, func(tag string) bool {
		return ofKit.MatchString(tag) && !strings.HasSuffix(tag, current) || ofNoKit.MatchString(tag)
	})
}

// images are the images of gradus's name and label in Docker whose tags are of those asked for, each
// once.
func images(ctx context.Context, cli docker.CLI, of func(tag string) bool) ([]string, error) {
	asked, cancel := context.WithTimeout(ctx, docker.Timeout)
	defer cancel()
	out, err := cli.Run(asked, "image", "ls", "--filter", "label="+Label, "--format", "{{.Repository}}:{{.Tag}}", Repository)
	if err != nil {
		return nil, err
	}
	var images []string
	for line := range strings.Lines(string(out)) {
		image := strings.TrimSpace(line)
		if tag, found := strings.CutPrefix(image, Repository+":"); found && of(tag) && !slices.Contains(images, image) {
			images = append(images, image)
		}
	}
	return images, nil
}

// removeImage removes the tag of an earlier image, unless a container was made of the image, and
// says what became of it. An image gone already, as another kit's builder may have removed one of no
// kit, is no news.
func (b *Builder) removeImage(image string) {
	switch removed, err := removeImage(b.ctx, b.cli, image); {
	case removed:
		b.logf("gradus: removed the image %s of an earlier version", image)
	case err != nil && b.ctx.Err() == nil:
		b.logf("gradus: kept the image %s of an earlier version: %s", image, oneLine(err))
	}
}

// removeImage removes the tag of the image, unless a container was made of the image: whether it did, and
// why it did not, nil for a tag that is not there.
func removeImage(ctx context.Context, cli docker.CLI, image string) (bool, error) {
	asked, cancel := context.WithTimeout(ctx, docker.Timeout)
	defer cancel()
	users, err := cli.Run(asked, "container", "ls", "--all", "--filter", "ancestor="+image, "--format", "{{.Names}}")
	if err != nil {
		return false, fmt.Errorf("whether a container uses it is not known: %w", err)
	}
	if names := strings.Fields(string(users)); len(names) > 0 {
		return false, fmt.Errorf("the container %s uses it", strings.Join(names, ", "))
	}
	return removeNamed(ctx, cli, "no such image", "image", "rm", image)
}

// removeNamed runs the command of docker that removes one thing: whether it did, and why it did not, nil
// for one that is not there, as the words say.
func removeNamed(ctx context.Context, cli docker.CLI, notThere string, args ...string) (bool, error) {
	removing, cancel := context.WithTimeout(ctx, removeTimeout)
	defer cancel()
	_, err := cli.Run(removing, args...)
	if missing(err, notThere) {
		return false, nil
	}
	return err == nil, err
}

// removeVolume removes the volume of an earlier version, which Docker refuses while a container
// uses it, and says so if it was there.
func (b *Builder) removeVolume(volume string) {
	switch removed, err := removeNamed(b.ctx, b.cli, "no such volume", "volume", "rm", volume); {
	case removed:
		b.logf("gradus: removed the volume %s, the cache of an earlier version", volume)
	case err != nil && b.ctx.Err() == nil:
		b.logf("gradus: kept the volume %s, the cache of an earlier version: %s", volume, oneLine(err))
	}
}

// oneLine is the error on one line, so that a line of the log is one event: docker may say what
// failed in several.
func oneLine(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}

// missing says whether docker failed because what it was to remove is not there, as its words say.
func missing(err error, words string) bool {
	failed := new(docker.Error)
	return errors.As(err, &failed) && strings.Contains(strings.ToLower(failed.Stderr), words)
}
