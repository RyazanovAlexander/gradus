package image

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/RyazanovAlexander/gradus/internal/docker"
	"github.com/RyazanovAlexander/gradus/kits"
)

// What follows is of the kits that are no more, which no builder is of (DECISIONS.md, entry 41): once a
// build of any kit ends well, what Docker holds for the learner's uid of the kits the binary once had,
// Config.Retired, leaves it, as the images of earlier versions do (prune.go); and what it holds of a kit of
// the learner's own whose folder is not where gradus looks is told of in gradus's log, with the commands
// that remove it, and stays: only the learner knows whether another folder of courses uses it. A kit of the
// binary gradus does not know is of a newer gradus, of another branch or of the tests, and stays untold.

// tidy removes what is left of the retired kits, and tells of the learner's own that are lost. It ends with
// ctx, that of the build it follows: with gradus, or once the kit built is deleted, whose deletion waits
// for its build. While the build of another kit tidies, there is nothing to do.
func (bs *Builders) tidy(ctx context.Context) {
	if !bs.tidying.TryLock() {
		return
	}
	defer bs.tidying.Unlock()
	if len(bs.cfg.Retired) > 0 && ctx.Err() == nil {
		bs.removeRetired(ctx)
	}
	if bs.cfg.Lost != nil && ctx.Err() == nil {
		bs.tellOfLost(ctx)
	}
}

// removeRetired removes the images of the retired kits, of any version and any gid of the uid, by their
// tags, and the volumes of their caches, and says so in the log.
func (bs *Builders) removeRetired(ctx context.Context) {
	found, err := images(ctx, bs.cfg.Docker, func(tag string) bool {
		for _, id := range bs.cfg.Retired {
			if ofKit, _ := earlierTags(bs.cfg.UID, kits.Kit{ID: id}); ofKit.MatchString(tag) {
				return true
			}
		}
		return false
	})
	if err != nil && ctx.Err() == nil {
		bs.logf("gradus: the images of the kits gradus no longer has were not looked for: %s", oneLine(err))
	}
	for _, image := range found {
		if ctx.Err() != nil {
			return
		}
		removed, err := removeImage(ctx, bs.cfg.Docker, image)
		bs.sayRemoved(ctx, "the image "+image, removed, err)
	}
	for _, id := range bs.cfg.Retired {
		if ctx.Err() != nil {
			return
		}
		volume := CacheVolume(bs.cfg.UID, kits.Kit{ID: id})
		removed, err := removeNamed(ctx, bs.cfg.Docker, "no such volume", "volume", "rm", volume)
		bs.sayRemoved(ctx, "the volume "+volume, removed, err)
	}
}

// sayRemoved says what became of a thing of a retired kit: nothing of one that was not there, nor of one
// whose removal the end of ctx cut short.
func (bs *Builders) sayRemoved(ctx context.Context, what string, removed bool, err error) {
	switch {
	case removed:
		bs.logf("gradus: removed %s of a kit gradus no longer has", what)
	case err != nil && ctx.Err() == nil:
		bs.logf("gradus: kept %s of a kit gradus no longer has: %s", what, oneLine(err))
	}
}

// lost is what Docker holds of a kit of the learner's own that has no folder.
type lost struct {
	kit             kits.Kit
	images, volumes []string
}

// tellOfLost says in the log what Docker holds of the learner's own kits that have no folder, a line for
// each kit, once while gradus runs, with the commands that remove it.
func (bs *Builders) tellOfLost(ctx context.Context) {
	byName := map[string]*lost{}
	var names []string
	of := func(kit kits.Kit) *lost {
		name := inDocker(kit)
		if byName[name] == nil {
			byName[name] = &lost{kit: kit}
			names = append(names, name)
		}
		return byName[name]
	}
	uid := strconv.Itoa(bs.cfg.UID)
	ownTag := regexp.MustCompile("^" + uid + "-[0-9]+-(.+)-([0-9a-f]{8})-[0-9a-f]{" + strconv.Itoa(hashLength) + "}$")
	ownVolume := regexp.MustCompile("^gradus-cache-" + uid + "-(.+)-([0-9a-f]{8})$")
	found, err := images(ctx, bs.cfg.Docker, func(tag string) bool { return named(ownTag, tag).Own() })
	if err == nil {
		for _, image := range found {
			it := of(named(ownTag, strings.TrimPrefix(image, Repository+":")))
			it.images = append(it.images, image)
		}
		found, err = volumes(ctx, bs.cfg.Docker, "gradus-cache-"+uid+"-")
		for _, volume := range found {
			if kit := named(ownVolume, volume); kit.Own() {
				it := of(kit)
				it.volumes = append(it.volumes, volume)
			}
		}
	}
	if err != nil && ctx.Err() == nil {
		bs.logf("gradus: what Docker holds of the learner's own kits that are gone was not looked for whole: %s", oneLine(err))
	}
	for _, name := range names {
		if ctx.Err() != nil {
			return
		}
		if why := bs.cfg.Lost(byName[name].kit); why != "" && !bs.told[name] {
			bs.told[name] = true
			it := byName[name]
			what, them := it.what()
			bs.logf("gradus: Docker holds %s of the learner's own kit %s, and gradus does not remove %s: %s. If nothing uses %s: %s",
				what, it.kit.ID, them, why, them, it.commands())
		}
	}
}

// named is the kit whose names in Docker the pattern tells, its id and its home; the zero Kit for a name
// that does not match.
func named(pattern *regexp.Regexp, name string) kits.Kit {
	m := pattern.FindStringSubmatch(name)
	if m == nil {
		return kits.Kit{}
	}
	return kits.Kit{ID: m[1], Home: m[2]}
}

// volumes are the volumes in Docker whose names hold the words, as its filter finds them, anywhere.
func volumes(ctx context.Context, cli docker.CLI, words string) ([]string, error) {
	asked, cancel := context.WithTimeout(ctx, docker.Timeout)
	defer cancel()
	out, err := cli.Run(asked, "volume", "ls", "--filter", "name="+words, "--format", "{{.Name}}")
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(out)), nil
}

// what is what Docker holds of it, and the pronoun of that.
func (l *lost) what() (what, them string) {
	switch {
	case len(l.volumes) > 0 && len(l.images) > 0:
		return "the image and the cache", "them"
	case len(l.volumes) > 0:
		return "the cache", "it"
	case len(l.images) > 1:
		return "the images", "them"
	}
	return "the image", "it"
}

// commands are the commands that remove it, for the learner's shell: the names hold no letter a shell
// reads otherwise, as Docker takes none.
func (l *lost) commands() string {
	var commands []string
	if len(l.images) > 0 {
		commands = append(commands, "docker image rm "+strings.Join(l.images, " "))
	}
	if len(l.volumes) > 0 {
		commands = append(commands, "docker volume rm "+strings.Join(l.volumes, " "))
	}
	return strings.Join(commands, "; ")
}
