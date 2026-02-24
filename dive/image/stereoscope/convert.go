package stereoscope

import (
	"archive/tar"
	"io"
	"path"
	"strings"

	"github.com/anchore/stereoscope/pkg/file"
	scfiletree "github.com/anchore/stereoscope/pkg/filetree"
	scimage "github.com/anchore/stereoscope/pkg/image"
	"github.com/google/go-containerregistry/pkg/name"

	"github.com/wagoodman/dive/dive/filetree"
	"github.com/wagoodman/dive/dive/image"
)

// stereoscopeToTarType maps stereoscope file.Type to tar.Typeflag.
func stereoscopeToTarType(t file.Type) byte {
	switch t {
	case file.TypeRegular:
		return tar.TypeReg
	case file.TypeHardLink:
		return tar.TypeLink
	case file.TypeSymLink:
		return tar.TypeSymlink
	case file.TypeDirectory:
		return tar.TypeDir
	case file.TypeCharacterDevice:
		return tar.TypeChar
	case file.TypeBlockDevice:
		return tar.TypeBlock
	case file.TypeFIFO:
		return tar.TypeFifo
	default:
		return tar.TypeReg
	}
}

// toDiveFileInfo converts stereoscope IndexEntry to dive FileInfo, optionally
// reading from opener to compute content hash for non-directories.
func toDiveFileInfo(entry scfiletree.IndexEntry, opener func() (io.ReadCloser, error)) filetree.FileInfo {
	md := entry.Metadata
	tarType := stereoscopeToTarType(md.Type)
	var hash uint64
	if md.Type != file.TypeDirectory && opener != nil {
		rc, err := opener()
		if err == nil {
			hash = filetree.HashFromReader(rc)
			_ = rc.Close()
		}
	}
	return filetree.NewFileInfoWithHash(
		md.Path,
		tarType,
		md.LinkDestination,
		md.Size(),
		md.Mode(),
		md.UserID,
		md.GroupID,
		md.IsDir(),
		hash,
	)
}

// ToDiveImage converts a stereoscope Image (after Read()) into dive's image.Image.
func ToDiveImage(scImg *scimage.Image, requestID string) (*image.Image, error) {
	if scImg == nil || len(scImg.Layers) == 0 {
		return &image.Image{Request: requestID, Trees: nil, Layers: nil}, nil
	}

	trees := make([]*filetree.FileTree, 0, len(scImg.Layers))
	layers := make([]*image.Layer, 0, len(scImg.Layers))

	history := scImg.Metadata.Config.History
	histIdx := 0

	for idx, scLayer := range scImg.Layers {
		ft, ok := scLayer.Tree.(*scfiletree.FileTree)
		if !ok {
			return nil, &errUnsupportedLayerTree{idx: idx}
		}

		diveTree := filetree.NewFileTree()
		diveTree.Name = scLayer.Metadata.Digest
		allTypes := file.AllTypes()
		refs := ft.AllFiles(allTypes...)

		for _, ref := range refs {
			entry, err := scImg.FileCatalog.Get(ref)
			if err != nil {
				continue
			}
			ref := ref
			opener := func() (io.ReadCloser, error) {
				return scImg.FileCatalog.Open(ref)
			}
			info := toDiveFileInfo(entry, opener)
			diveTree.FileSize += uint64(info.Size)
			if _, _, err := diveTree.AddPath(path.Clean(string(ref.RealPath)), info); err != nil {
				return nil, err
			}
		}

		trees = append(trees, diveTree)

		command := "(missing)"
		for histIdx < len(history) && history[histIdx].EmptyLayer {
			histIdx++
		}
		if histIdx < len(history) {
			command = strings.TrimPrefix(history[histIdx].CreatedBy, "/bin/sh -c ")
			histIdx++
		}

		layerSize := uint64(scLayer.Metadata.Size)

		layers = append(layers, &image.Layer{
			Id:      scLayer.Metadata.Digest,
			Index:   idx,
			Command: command,
			Size:    layerSize,
			Tree:    diveTree,
			Names:   tagsToStrings(scImg.Metadata.Tags),
			Digest:  scLayer.Metadata.Digest,
		})
	}

	return &image.Image{
		Request: requestID,
		Trees:   trees,
		Layers:  layers,
	}, nil
}

func tagsToStrings(tags []name.Tag) []string {
	if len(tags) == 0 {
		return []string{"(unavailable)"}
	}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		out = append(out, t.String())
	}
	return out
}

type errUnsupportedLayerTree struct{ idx int }

func (e *errUnsupportedLayerTree) Error() string {
	return "stereoscope layer tree is not *filetree.FileTree"
}
