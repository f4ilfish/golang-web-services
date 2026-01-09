package main

import (
	//"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

func main() {
	out := os.Stdout
	if !(len(os.Args) == 2 || len(os.Args) == 3) {
		panic("usage go run main.go . [-f]")
	}
	path := os.Args[1]
	printFiles := len(os.Args) == 3 && os.Args[2] == "-f"
	err := dirTree(out, path, printFiles)
	if err != nil {
		panic(err.Error())
	}
}

type Node interface {
	Name() string
	String() string
}

type nodeBase struct {
	name string
}

func (e *nodeBase) Name() string {
	return e.name
}

type Directory struct {
	nodeBase
	path  string
	nodes []Node
}

func (d *Directory) String() string {
	return d.name
}

func (d *Directory) Sort() {
	sort.Slice(d.nodes, func(i, j int) bool {
		return d.nodes[i].Name() < d.nodes[j].Name()
	})
}

type Byte int64

type File struct {
	nodeBase
	size Byte
}

func (f *File) String() string {
	if f.size == 0 {
		return fmt.Sprintf("%s (empty)", f.name)
	} else {
		return fmt.Sprintf("%s (%db)", f.name, f.size)
	}
}

func (f *File) loadSize(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("bad info: %v", err)
	}
	f.size = Byte(info.Size())
	return nil
}

func loadDirectory(name string, path string, isPrintFiles bool) (*Directory, error) {
	nodes, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("read directory %q: %w", path, err)
	}
	directory := Directory{
		nodeBase: nodeBase{name: name},
		path:     path,
		nodes:    make([]Node, 0, len(nodes)),
	}
	for _, node := range nodes {
		name := node.Name()
		subPath := filepath.Join(path, name)
		if node.IsDir() {
			subDirectory, err := loadDirectory(name, subPath, isPrintFiles)
			if err != nil {
				return nil, fmt.Errorf("read directory %q: %w", path, err)
			}
			subDirectory.Sort()
			directory.nodes = append(directory.nodes, subDirectory)
		} else {
			if !isPrintFiles {
				continue
			}
			file := File{
				nodeBase: nodeBase{name: name},
				size:     0,
			}
			err := file.loadSize(subPath)
			if err != nil {
				return nil, fmt.Errorf("read file %q: %w", path, err)
			}
			directory.nodes = append(directory.nodes, &file)
		}
	}
	directory.Sort()
	return &directory, nil
}

func prettyPrintDirectory(out io.Writer, directory *Directory, prefixes []bool) {
	for i, node := range directory.nodes {
		last := i == len(directory.nodes)-1
		ident := ""
		for _, draw := range prefixes {
			if draw {
				ident += "│\t"
			} else {
				ident += "\t"
			}
		}
		symbol := "├───"
		if last {
			symbol = "└───"
		}
		fmt.Fprintf(out, "%s%s%s\n", ident, symbol, node.String())
		if dir, ok := node.(*Directory); ok {
			prettyPrintDirectory(out, dir, append(prefixes, !last))
		}
	}
}

func dirTree(out io.Writer, path string, isPrintFiles bool) error {
	directory, err := loadDirectory("", path, isPrintFiles)
	if err != nil {
		return fmt.Errorf("read directory %q: %w", path, err)
	}
	prettyPrintDirectory(out, directory, []bool{})
	return nil
}
