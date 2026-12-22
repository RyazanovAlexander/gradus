// Package image is the image of a kit's container (DECISIONS.md, entries 35 and 41): wholly the
// kit's, built from the folder of its image, kits/<id>/image/, embedded in the binary, by the
// learner's own Docker, once, on the learner's explicit action, with the state of the build for the
// screen. gradus adds nothing to the image and requires nothing of it: it gives the build the
// learner's uid and gid as arguments, and names the image by the learner, the kit and the hash of
// what it is built from.
package image

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/RyazanovAlexander/gradus/kits"
)

// Repository is the name of the images, without their tag.
const Repository = "gradus-course"

// Label marks the images gradus built, key=value: `docker image ls --filter label=…` lists them.
const Label = "io.gradus.image=course"

// KitLabel is the key of the label that names an image's kit: io.gradus.kit=<id>.
const KitLabel = "io.gradus.kit"

// CacheVolume is the name of the named volume of Docker's that holds the cache of the kit's
// toolchain for the uid: one per uid, since a volume written by one uid refused another (entry 35,
// "The probe of the container"), and one per kit, so that two kits share no cache and a kit's can
// leave with its images (entry 41).
func CacheVolume(uid int, kit string) string {
	return "gradus-cache-" + strconv.Itoa(uid) + "-" + kit
}

// hashLength is how many hex digits of the hash of the files the tag holds.
const hashLength = 12

// Hash is the sha256 of the files of the context of the kit's image, each by its path, its length
// and its contents, in the order of their paths, in hex: any change of what the image is built from
// is another hash. The description of the kit's environment is no file of the context, and a word
// changed in it changes no hash (entry 41).
func Hash(kit kits.Kit) string {
	sum := sha256.New()
	for _, file := range kit.Image.Files {
		sum.Write([]byte(file.Path))
		sum.Write([]byte{0})
		sum.Write(binary.BigEndian.AppendUint64(nil, uint64(len(file.Content))))
		sum.Write(file.Content)
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// Tag is the image of the kit built from the files of hash for the uid and gid:
// gradus-course:<uid>-<gid>-<kit>-<the first 12 digits of hash>. A new uid, gid, kit or hash is
// another image, and so another build. Root, uid 0 or gid 0, has none, nor has a system with no uid.
func Tag(uid, gid int, kit, hash string) (string, error) {
	if uid < 0 || gid < 0 {
		return "", fmt.Errorf("this system gives gradus no uid and gid, which the image of a course is built for: Docker on it is not decided yet (uid %d, gid %d)", uid, gid)
	}
	// The container runs as the learner, with nothing of root: an image built for root would give
	// its user, the terminal and the model's commands, root's files and root's group.
	const asUser = ": the container of a course runs as the learner's own user, never as root; start gradus as your own user"
	if uid == 0 {
		return "", errors.New("gradus runs as root, uid 0" + asUser)
	}
	if gid == 0 {
		return "", errors.New("gradus runs in the group root, gid 0" + asUser)
	}
	if kit == "" {
		return "", errors.New("the image is of no kit")
	}
	if len(hash) < hashLength {
		return "", fmt.Errorf("the hash of the image's files is %q, shorter than %d digits", hash, hashLength)
	}
	return fmt.Sprintf("%s:%d-%d-%s-%s", Repository, uid, gid, kit, hash[:hashLength]), nil
}

// contextTar is the build's context as `docker build -` takes it on its stdin: the files of the
// kit's image, each at its path, of mode 0644, owned by root and of one fixed time, so that the same
// files are the same context. A mode the image needs, its Dockerfile gives: COPY --chmod.
func contextTar(kit kits.Kit) ([]byte, error) {
	var buf bytes.Buffer
	archive := tar.NewWriter(&buf)
	for _, file := range kit.Image.Files {
		header := &tar.Header{
			Typeflag: tar.TypeReg,
			Name:     file.Path,
			Mode:     0o644,
			Size:     int64(len(file.Content)),
			ModTime:  time.Unix(0, 0).UTC(),
			Format:   tar.FormatPAX,
		}
		if err := archive.WriteHeader(header); err != nil {
			return nil, err
		}
		if _, err := archive.Write(file.Content); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
