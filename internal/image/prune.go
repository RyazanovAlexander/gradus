package image

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/RyazanovAlexander/gradus/internal/docker"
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
func earlierTags(uid int, kit string) (ofKit, ofNoKit *regexp.Regexp) {
	prefix := "^" + strconv.Itoa(uid) + "-[0-9]+-"
	hash := "[0-9a-f]{" + strconv.Itoa(hashLength) + "}$"
	return regexp.MustCompile(prefix + regexp.QuoteMeta(kit) + "-" + hash), regexp.MustCompile(prefix + hash)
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
	asked, cancel := context.WithTimeout(b.ctx, docker.Timeout)
	defer cancel()
	out, err := b.cli.Run(asked, "image", "ls", "--filter", "label="+Label, "--format", "{{.Repository}}:{{.Tag}}", Repository)
	if err != nil {
		return nil, err
	}
	ofKit, ofNoKit := earlierTags(b.uid, b.kit.ID)
	// The image of these files for another gid of the uid is of this version, not an earlier one.
	current := "-" + b.tag[len(b.tag)-hashLength:]
	var images []string
	seen := map[string]bool{}
	for line := range strings.Lines(string(out)) {
		image := strings.TrimSpace(line)
		tag, found := strings.CutPrefix(image, Repository+":")
		earlierOfKit := ofKit.MatchString(tag) && !strings.HasSuffix(tag, current)
		if !found || seen[image] || !earlierOfKit && !ofNoKit.MatchString(tag) {
			continue
		}
		seen[image] = true
		images = append(images, image)
	}
	return images, nil
}

// removeImage removes the tag of an earlier image, unless a container was made of the image, and
// says what became of it. An image gone already, as another kit's builder may have removed one of no
// kit, is no news.
func (b *Builder) removeImage(image string) {
	asked, cancel := context.WithTimeout(b.ctx, docker.Timeout)
	users, err := b.cli.Run(asked, "container", "ls", "--all", "--filter", "ancestor="+image, "--format", "{{.Names}}")
	cancel()
	if b.ctx.Err() != nil {
		return
	}
	if err != nil {
		b.logf("gradus: kept the image %s of an earlier version: whether a container uses it is not known: %s", image, oneLine(err))
		return
	}
	if names := strings.Fields(string(users)); len(names) > 0 {
		b.logf("gradus: kept the image %s of an earlier version: the container %s uses it", image, strings.Join(names, ", "))
		return
	}
	removing, cancel := context.WithTimeout(b.ctx, removeTimeout)
	defer cancel()
	switch _, err := b.cli.Run(removing, "image", "rm", image); {
	case err == nil:
		b.logf("gradus: removed the image %s of an earlier version", image)
	case missing(err, "no such image"), b.ctx.Err() != nil:
	default:
		b.logf("gradus: kept the image %s of an earlier version: %s", image, oneLine(err))
	}
}

// removeVolume removes the volume of an earlier version, which Docker refuses while a container
// uses it, and says so if it was there.
func (b *Builder) removeVolume(volume string) {
	removing, cancel := context.WithTimeout(b.ctx, removeTimeout)
	defer cancel()
	switch _, err := b.cli.Run(removing, "volume", "rm", volume); {
	case err == nil:
		b.logf("gradus: removed the volume %s, the cache of an earlier version", volume)
	case missing(err, "no such volume"), b.ctx.Err() != nil:
	default:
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
