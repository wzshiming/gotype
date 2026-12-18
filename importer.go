package gotype

import (
	"go/ast"
	"go/build"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
)

// Importer Go source type analyzer
type Importer struct {
	fset             *token.FileSet
	mode             goparser.Mode
	bufType          map[string]Type
	bufBuild         map[string]*build.Package
	bufBuildErr      map[string]error
	errorHandler     func(error)
	importHandler    func(path, src, dir string)
	isCommentLocator bool
	ctx              build.Context
	gopath           []string
}

// NewImporter creates a new importer
func NewImporter(options ...Option) *Importer {
	i := &Importer{
		fset:        token.NewFileSet(),
		mode:        goparser.ParseComments,
		bufType:     map[string]Type{},
		bufBuild:    map[string]*build.Package{},
		bufBuildErr: map[string]error{},
		errorHandler: func(err error) {
			return
		},
		ctx:    build.Default,
		gopath: filepath.SplitList(build.Default.GOPATH),
	}
	for _, v := range options {
		v(i)
	}
	return i
}

// ImportPackage returns the scope of an already parsed package.
// The result is cached by path.
func (i *Importer) ImportPackage(path string, pkg *ast.Package) (Type, error) {
	t, ok := i.bufType[path]
	if ok {
		return t, nil
	}
	np := newParser(i, i.isCommentLocator, "", path, false)
	t = np.ParsePackage(pkg)
	i.bufType[path] = t
	return t, nil
}

// ImportFile returns the scope of an already parsed file.
// The result is cached by path.
func (i *Importer) ImportFile(path string, f *ast.File) (Type, error) {
	t, ok := i.bufType[path]
	if ok {
		return t, nil
	}
	np := newParser(i, i.isCommentLocator, "", path, false)
	t = np.ParseFile(f)
	i.bufType[path] = t
	return t, nil
}

// ImportSource parses src as a Go source file and returns its scope.
// The result is cached by path: importing the same path again returns the
// first result, even if src differs.
func (i *Importer) ImportSource(path string, src []byte) (Type, error) {
	f, err := goparser.ParseFile(i.fset, path, src, i.mode)
	if err != nil {
		return nil, err
	}
	return i.ImportFile(path, f)
}

// FileSet returns the FileSet
func (i *Importer) FileSet() *token.FileSet {
	return i.fset
}

// ImportBuild returns details about the Go package named by the import path.
func (i *Importer) ImportBuild(path string, src string) (*build.Package, error) {
	if !filepath.IsAbs(src) {
		abs, err := filepath.Abs(src)
		if err != nil {
			return nil, err
		}
		src = abs
	}
	k := path + " " + src
	if v, ok := i.bufBuild[k]; ok {
		return v, nil
	}
	// Failures are cached too: finding a package can run the go command,
	// which is slow, and the error is reported only once.
	if err, ok := i.bufBuildErr[k]; ok {
		return nil, err
	}
	imp, err := i.ctx.Import(path, src, 0)
	if err != nil {
		i.bufBuildErr[k] = err
		i.appendError(err)
		return nil, err
	}
	i.bufBuild[k] = imp
	return imp, nil
}

// appendError append error
func (i *Importer) appendError(err error) {
	if i.errorHandler != nil {
		i.errorHandler(err)
	}
}

// ImportName returns the name of the package with the given import path
// and whether it is found in GOROOT.
func (i *Importer) ImportName(path string, src string) (name string, goroot bool) {
	imp, err := i.ImportBuild(path, src)
	if err != nil {
		return "", false
	}
	return imp.Name, imp.Goroot
}

// Import returns the scope of the package with the given import path,
// resolved relative to the directory src as the go command would.
// The result is cached by package directory.
func (i *Importer) Import(path string, src string) (Type, error) {
	imp, err := i.ImportBuild(path, src)
	if err != nil {
		return nil, err
	}
	dir := imp.Dir

	tt, ok := i.bufType[dir]
	if ok {
		return tt, nil
	}
	if i.importHandler != nil {
		i.importHandler(path, src, dir)
	}

	m := map[string]bool{}
	for _, v := range imp.GoFiles {
		m[v] = true
	}

	for _, v := range imp.CgoFiles {
		m[v] = true
	}

	p, err := goparser.ParseDir(i.fset, dir, func(fi os.FileInfo) bool {
		return m[fi.Name()]
	}, i.mode)

	if err != nil {
		i.appendError(err)
		return nil, err
	}

	for _, v := range p {
		np := newParser(i, i.isCommentLocator, dir, imp.ImportPath, imp.Goroot)
		t := np.ParsePackage(v)
		i.bufType[dir] = t
		return t, nil
	}
	err = &NoGoError{path}
	i.appendError(err)
	return nil, err
}

// NoGoError is the error used by Import to describe a directory
// containing no Go source files.
type NoGoError struct {
	Dir string
}

func (e *NoGoError) Error() string {
	return "no Go source code files in " + e.Dir
}
