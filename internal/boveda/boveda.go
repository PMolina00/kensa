// Package boveda loads an Obsidian vault once and exposes it to the rules as
// read-only data.
package boveda

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Boveda holds the notes and attachments of an Obsidian vault folder.
type Boveda struct {
	// Raiz is the absolute path of the loaded folder.
	Raiz string
	// Notas holds every .md note, sorted by path.
	Notas []*Nota
	// Indice groups notes by name without extension (names may repeat).
	Indice map[string][]*Nota
	// Adjuntos lists the relative paths (with "/") of non-.md files.
	Adjuntos []string
}

// carpetaIgnorada reports whether a folder is never walked: hidden folders
// (name starting with a dot, such as .obsidian, .git or .trash).
func carpetaIgnorada(nombre string) bool { return strings.HasPrefix(nombre, ".") }

// Cargar walks the root folder and returns the whole vault.
func Cargar(raiz string) (*Boveda, error) {
	abs, err := filepath.Abs(raiz)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("cannot read vault \"%s\": path does not exist", raiz)
	case errors.Is(err, fs.ErrPermission):
		return nil, fmt.Errorf("cannot read vault \"%s\": permission denied", raiz)
	case err != nil:
		return nil, fmt.Errorf("cannot read vault \"%s\": %w", raiz, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("cannot read vault \"%s\": not a directory", raiz)
	}
	b := &Boveda{Raiz: abs, Indice: map[string][]*Nota{}}
	err = filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != abs && carpetaIgnorada(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(abs, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !strings.EqualFold(filepath.Ext(rel), ".md") {
			b.Adjuntos = append(b.Adjuntos, rel)
			return nil
		}
		datos, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		n := nuevaNota(rel, string(datos))
		b.Notas = append(b.Notas, n)
		b.Indice[n.Nombre] = append(b.Indice[n.Nombre], n)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading vault \"%s\": %w", raiz, err)
	}
	sort.Slice(b.Notas, func(i, j int) bool { return b.Notas[i].Ruta < b.Notas[j].Ruta })
	sort.Strings(b.Adjuntos)
	return b, nil
}

// Resolver returns the note a wikilink target points to, or nil if there is
// none. Leading folders and the .md extension are ignored. When the name is
// repeated it returns the first note by path.
func (b *Boveda) Resolver(destino string) *Nota {
	destino = strings.TrimSuffix(strings.TrimSpace(destino), ".md")
	if i := strings.LastIndex(destino, "/"); i >= 0 {
		destino = destino[i+1:]
	}
	if ns := b.Indice[destino]; len(ns) > 0 {
		return ns[0]
	}
	return nil
}

// ExisteAdjunto reports whether a target (e.g. from ![[photo.png]]) matches a
// non-.md file, by full relative path or by file name.
func (b *Boveda) ExisteAdjunto(destino string) bool {
	destino = strings.TrimSpace(destino)
	for _, a := range b.Adjuntos {
		if a == destino || strings.HasSuffix(a, "/"+destino) {
			return true
		}
	}
	return false
}
