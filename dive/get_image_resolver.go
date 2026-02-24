package dive

import (
	"fmt"
	"strings"

	scimage "github.com/anchore/stereoscope/pkg/image"
	"github.com/wagoodman/dive/dive/image"
	"github.com/wagoodman/dive/dive/image/stereoscope"
)

const (
	SourceUnknown ImageSource = iota
	SourceDockerEngine
	SourcePodmanEngine
	SourceDockerArchive
)

type ImageSource int

var ImageSources = []string{SourceDockerEngine.String(), SourcePodmanEngine.String(), SourceDockerArchive.String()}

func (r ImageSource) String() string {
	return [...]string{"unknown", "docker", "podman", "docker-archive"}[r]
}

func ParseImageSource(r string) ImageSource {
	switch r {
	case SourceDockerEngine.String():
		return SourceDockerEngine
	case SourcePodmanEngine.String():
		return SourcePodmanEngine
	case SourceDockerArchive.String():
		return SourceDockerArchive
	case "docker-tar":
		return SourceDockerArchive
	default:
		return SourceUnknown
	}
}

func DeriveImageSource(image string) (ImageSource, string) {
	s := strings.SplitN(image, "://", 2)
	if len(s) < 2 {
		return SourceUnknown, ""
	}
	scheme, imageSource := s[0], s[1]

	switch scheme {
	case SourceDockerEngine.String():
		return SourceDockerEngine, imageSource
	case SourcePodmanEngine.String():
		return SourcePodmanEngine, imageSource
	case SourceDockerArchive.String():
		return SourceDockerArchive, imageSource
	case "docker-tar":
		return SourceDockerArchive, imageSource
	}
	return SourceUnknown, ""
}

func GetImageResolver(r ImageSource) (image.Resolver, error) {
	switch r {
	case SourceDockerEngine:
		return stereoscope.NewResolver(scimage.DockerDaemonSource), nil
	case SourcePodmanEngine:
		return stereoscope.NewResolver(scimage.PodmanDaemonSource), nil
	case SourceDockerArchive:
		// empty source: stereoscope auto-detects from path (docker-archive, oci-archive, etc.)
		return stereoscope.NewResolver(scimage.Source("")), nil
	}

	return nil, fmt.Errorf("unable to determine image resolver")
}
