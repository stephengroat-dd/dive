package stereoscope

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/anchore/stereoscope"
	"github.com/anchore/stereoscope/pkg/file"
	scimage "github.com/anchore/stereoscope/pkg/image"

	"github.com/wagoodman/dive/dive/image"
)

// resolver implements image.Resolver using stereoscope (go-containerregistry).
type resolver struct {
	source   scimage.Source
	lastImg  *scimage.Image
	lastID   string
}

// NewResolver returns a resolver that fetches images via stereoscope from the given source.
// Source can be empty to auto-detect (docker daemon, oci archive, etc.).
func NewResolver(source scimage.Source) image.Resolver {
	return &resolver{source: source}
}

func (r *resolver) Name() string {
	if r.source != "" {
		return "stereoscope-" + string(r.source)
	}
	return "stereoscope"
}

func (r *resolver) Fetch(ctx context.Context, id string) (*image.Image, error) {
	var scImg *scimage.Image
	var err error

	if r.source != "" {
		scImg, err = stereoscope.GetImageFromSource(ctx, id, r.source)
	} else {
		scImg, err = stereoscope.GetImage(ctx, id)
	}
	if err != nil {
		return nil, err
	}

	if err := scImg.Read(); err != nil {
		_ = scImg.Cleanup()
		return nil, err
	}

	diveImg, err := ToDiveImage(scImg, id)
	if err != nil {
		_ = scImg.Cleanup()
		return nil, err
	}

	// Keep reference for Extract; caller can clear by not reusing resolver after Fetch
	if r.lastImg != nil {
		_ = r.lastImg.Cleanup()
	}
	r.lastImg = scImg
	r.lastID = id

	return diveImg, nil
}

func (r *resolver) Build(ctx context.Context, args []string) (*image.Image, error) {
	return nil, fmt.Errorf("build not supported by stereoscope resolver (use docker or podman source)")
}

func (r *resolver) Extract(ctx context.Context, id string, layerID string, pathInLayer string) error {
	if r.lastImg == nil || r.lastID != id {
		return fmt.Errorf("no image loaded for %q (Extract only works after Fetch)", id)
	}

	var layerIdx int = -1
	for i, l := range r.lastImg.Layers {
		if l.Metadata.Digest == layerID {
			layerIdx = i
			break
		}
	}
	if layerIdx < 0 {
		return fmt.Errorf("layer %q not found", layerID)
	}

	pathInTree := file.Path(pathInLayer)
	if pathInTree != "" && pathInTree[0] != '/' {
		pathInTree = "/" + pathInTree
	}

	rc, err := r.lastImg.Layers[layerIdx].OpenPath(pathInTree)
	if err != nil {
		return err
	}
	defer rc.Close()

	target := strings.TrimPrefix(pathInLayer, "/")
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}
	f, err := os.Create(target)
	if err != nil {
		return err
	}
	_, err = f.ReadFrom(rc)
	if closeErr := f.Close(); closeErr != nil && err == nil {
		err = closeErr
	}
	return err
}
