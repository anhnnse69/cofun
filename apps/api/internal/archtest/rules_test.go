package archtest

import (
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const MODULE_IMPORT_PREFIX = "cofun/apps/api/internal/modules/"

var (
	snakeFilePattern    = regexp.MustCompile(`^[a-z0-9_]+\.go$`)
	upperSnakePattern   = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
	pascalCasePattern   = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	camelCasePattern    = regexp.MustCompile(`^[a-z][A-Za-z0-9]*$`)
	testFunctionPattern = regexp.MustCompile(`^Test[A-Z][A-Za-z0-9_]*$`)
)

/**
 * apiRoot locates the apps/api module root relative to the archtest package.
 */
func apiRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("locate apps/api root from %s: %v", wd, err)
	}
	return root
}

/**
 * collectGoFiles walks root and returns all Go source files, optionally including test files.
 */
func collectGoFiles(t *testing.T, root string, includeTests bool) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "vendor" || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		if !includeTests && strings.HasSuffix(path, "_test.go") {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
	return files
}

/**
 * hasDocBlock validates that doc uses standard multi-line Javadoc formatting.
 */
func hasDocBlock(doc *ast.CommentGroup) bool {
	if doc == nil || len(doc.List) == 0 {
		return false
	}
	text := strings.TrimSpace(doc.List[len(doc.List)-1].Text)
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) < 3 {
		return false
	}
	if strings.TrimSpace(lines[0]) != "/**" || strings.TrimSpace(lines[len(lines)-1]) != "*/" {
		return false
	}
	for _, line := range lines[1 : len(lines)-1] {
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed != "*" && !strings.HasPrefix(trimmed, "* ") {
			return false
		}
	}
	return true
}

/**
 * relPath converts an absolute file path to a slash-separated path relative to root.
 */
func relPath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

/**
 * TestGoDocBlocks enforces Javadoc doc blocks on every type, function, and method across apps/api, including tests.
 */
func TestGoDocBlocks(t *testing.T) {
	root := apiRoot(t)
	files := collectGoFiles(t, root, true)

	for _, path := range files {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("parse %s: %v", relPath(root, path), err)
		}

		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !hasDocBlock(d.Doc) {
					line := fset.Position(d.Pos()).Line
					t.Errorf("%s:%d: func/method %q missing /** ... */ doc block", relPath(root, path), line, d.Name.Name)
				}
			case *ast.GenDecl:
				if d.Tok != token.TYPE {
					continue
				}
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					doc := ts.Doc
					if doc == nil && !d.Lparen.IsValid() {
						doc = d.Doc
					}
					if !hasDocBlock(doc) {
						line := fset.Position(ts.Pos()).Line
						t.Errorf("%s:%d: type %q missing /** ... */ doc block", relPath(root, path), line, ts.Name.Name)
					}
				}
			}
		}
	}
}

/**
 * TestNoTrailingInlineComments forbids comments placed after code tokens on the same line.
 */
func TestNoTrailingInlineComments(t *testing.T) {
	root := apiRoot(t)
	files := collectGoFiles(t, root, true)
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", relPath(root, path), err)
		}
		fset := token.NewFileSet()
		tf := fset.AddFile(path, -1, len(src))
		var s scanner.Scanner
		s.Init(tf, src, nil, scanner.ScanComments)
		codeLines := make(map[int]token.Pos)
		for {
			pos, tok, lit := s.Scan()
			if tok == token.EOF {
				break
			}
			line := fset.Position(pos).Line
			if tok == token.COMMENT {
				if strings.HasPrefix(lit, "//go:") {
					continue
				}
				if codePos, hasCode := codeLines[line]; hasCode && codePos < pos {
					t.Errorf("%s:%d: trailing inline comment %q is forbidden", relPath(root, path), line, lit)
				}
				continue
			}
			if tok == token.SEMICOLON && lit == "\n" {
				continue
			}
			if _, exists := codeLines[line]; !exists {
				codeLines[line] = pos
			}
		}
	}
}

/**
 * TestDomainLayerBoundaries ensures module domain and service packages do not import forbidden infrastructure libraries.
 */
func TestDomainLayerBoundaries(t *testing.T) {
	root := apiRoot(t)
	files := collectGoFiles(t, root, true)
	domainForbidden := []string{
		"net/http",
		"github.com/jackc/pgx",
		"github.com/redis",
		"github.com/go-chi",
		"github.com/golang-jwt",
	}
	serviceForbidden := []string{
		"net/http",
		"github.com/jackc/pgx",
		"github.com/redis",
		"github.com/go-chi",
	}
	for _, path := range files {
		rel := relPath(root, path)
		if !strings.Contains(rel, "internal/modules/") {
			continue
		}
		var forbidden []string
		var layer string
		switch {
		case strings.Contains(rel, "/domain/"):
			forbidden = domainForbidden
			layer = "domain"
		case strings.Contains(rel, "/service/"):
			forbidden = serviceForbidden
			layer = "service"
		default:
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		for _, imp := range file.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)
			for _, prefix := range forbidden {
				if importPath == prefix || strings.HasPrefix(importPath, prefix+"/") {
					line := fset.Position(imp.Pos()).Line
					t.Errorf("%s:%d: %s package must not import %q", rel, line, layer, importPath)
				}
			}
		}
	}
}

/**
 * TestNoCrossModuleImports forbids direct internal imports between sibling business modules.
 */
func TestNoCrossModuleImports(t *testing.T) {
	root := apiRoot(t)
	files := collectGoFiles(t, root, true)
	for _, path := range files {
		rel := relPath(root, path)
		ownerModule, ok := moduleNameFromRelPath(rel)
		if !ok {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		for _, imp := range file.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)
			if !strings.HasPrefix(importPath, MODULE_IMPORT_PREFIX) {
				continue
			}
			rest := strings.TrimPrefix(importPath, MODULE_IMPORT_PREFIX)
			targetModule := strings.SplitN(rest, "/", 2)[0]
			if targetModule != "" && targetModule != ownerModule {
				line := fset.Position(imp.Pos()).Line
				t.Errorf("%s:%d: module %q must not import internal module %q (%q)", rel, line, ownerModule, targetModule, importPath)
			}
		}
	}
}

/**
 * moduleNameFromRelPath extracts the owning module name from an internal/modules/<name>/ path.
 */
func moduleNameFromRelPath(rel string) (string, bool) {
	const MARKER = "internal/modules/"
	idx := strings.Index(rel, MARKER)
	if idx == -1 {
		return "", false
	}
	rest := rel[idx+len(MARKER):]
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) == 0 || parts[0] == "" {
		return "", false
	}
	return parts[0], true
}

/**
 * TestDeclarationOrder enforces top-level declaration ordering: (const/var) -> (type) -> (func/method).
 */
func TestDeclarationOrder(t *testing.T) {
	root := apiRoot(t)
	files := collectGoFiles(t, root, false)
	for _, path := range files {
		rel := relPath(root, path)
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		// Phase 0 = const/var, Phase 1 = type, Phase 2 = func/method.
		phase := 0
		for _, decl := range file.Decls {
			line := fset.Position(decl.Pos()).Line
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				if d.Tok == token.CONST || d.Tok == token.VAR {
					if phase > 0 {
						t.Errorf("%s:%d: const/var declaration must appear before type and func declarations", rel, line)
					}
				} else if d.Tok == token.TYPE {
					if phase > 1 {
						t.Errorf("%s:%d: type declaration must appear before func declarations", rel, line)
					}
					if phase < 1 {
						phase = 1
					}
				}
			case *ast.FuncDecl:
				if phase < 2 {
					phase = 2
				}
			}
		}
	}
}

/**
 * TestFunctionLengthOrder enforces that functions and methods in each Go file are ordered from shortest to longest.
 */
func TestFunctionLengthOrder(t *testing.T) {
	root := apiRoot(t)
	files := collectGoFiles(t, root, false)
	for _, path := range files {
		rel := relPath(root, path)
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		prevLines := 0
		prevName := ""
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			start := fset.Position(fn.Pos()).Line
			end := fset.Position(fn.End()).Line
			lines := end - start + 1
			if lines < prevLines {
				t.Errorf("%s:%d: func %q (%d lines) must appear before longer func %q (%d lines)", rel, start, fn.Name.Name, lines, prevName, prevLines)
			}
			prevLines = lines
			prevName = fn.Name.Name
		}
	}
}

/**
 * TestNamingConventions enforces snake_case files, UPPER_SNAKE_CASE constants, PascalCase exported, and camelCase unexported identifiers.
 */
func TestNamingConventions(t *testing.T) {
	root := apiRoot(t)
	files := collectGoFiles(t, root, false)
	for _, path := range files {
		rel := relPath(root, path)
		base := filepath.Base(path)
		if !snakeFilePattern.MatchString(base) {
			t.Errorf("%s: file name %q must be snake_case", rel, base)
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				name := d.Name.Name
				line := fset.Position(d.Pos()).Line
				if d.Name.IsExported() {
					if !pascalCasePattern.MatchString(name) && !testFunctionPattern.MatchString(name) {
						t.Errorf("%s:%d: exported func/method %q must be PascalCase", rel, line, name)
					}
				} else if !camelCasePattern.MatchString(name) {
					t.Errorf("%s:%d: unexported func/method %q must be camelCase", rel, line, name)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						name := s.Name.Name
						line := fset.Position(s.Pos()).Line
						if s.Name.IsExported() && !pascalCasePattern.MatchString(name) {
							t.Errorf("%s:%d: exported type %q must be PascalCase", rel, line, name)
						} else if !s.Name.IsExported() && !camelCasePattern.MatchString(name) {
							t.Errorf("%s:%d: unexported type %q must be camelCase", rel, line, name)
						}
					case *ast.ValueSpec:
						for _, ident := range s.Names {
							name := ident.Name
							if name == "_" {
								continue
							}
							line := fset.Position(ident.Pos()).Line
							if d.Tok == token.CONST {
								if !upperSnakePattern.MatchString(name) {
									t.Errorf("%s:%d: const %q must be UPPER_SNAKE_CASE", rel, line, name)
								}
							} else if ident.IsExported() {
								if !pascalCasePattern.MatchString(name) {
									t.Errorf("%s:%d: exported var %q must be PascalCase", rel, line, name)
								}
							} else if !camelCasePattern.MatchString(name) {
								t.Errorf("%s:%d: unexported var %q must be camelCase", rel, line, name)
							}
						}
					}
				}
			}
		}
	}
}
