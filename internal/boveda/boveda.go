// Paquete boveda carga una bóveda de Obsidian una sola vez y la expone como
// datos de solo lectura para las reglas.
package boveda

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Boveda es el conjunto de notas y adjuntos de una carpeta de Obsidian.
type Boveda struct {
	// Raiz es la ruta absoluta de la carpeta cargada.
	Raiz string
	// Notas contiene todas las notas .md, ordenadas por ruta.
	Notas []*Nota
	// Indice agrupa las notas por nombre sin extensión (puede haber duplicados).
	Indice map[string][]*Nota
	// Adjuntos lista las rutas relativas (con "/") de los archivos no-md.
	Adjuntos []string
}

// carpetaIgnorada indica si una carpeta no se recorre nunca: las ocultas
// (nombre que empieza por punto, como .obsidian, .git, .trash o .claude).
func carpetaIgnorada(nombre string) bool { return strings.HasPrefix(nombre, ".") }

// Cargar recorre la carpeta raiz y devuelve la bóveda completa.
func Cargar(raiz string) (*Boveda, error) {
	abs, err := filepath.Abs(raiz)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s no es una carpeta", raiz)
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
		return nil, err
	}
	sort.Slice(b.Notas, func(i, j int) bool { return b.Notas[i].Ruta < b.Notas[j].Ruta })
	sort.Strings(b.Adjuntos)
	return b, nil
}

// Resolver devuelve la nota a la que apunta un destino de wikilink, o nil si
// no existe. Ignora carpetas previas y la extensión .md. Si el nombre está
// repetido devuelve la primera por ruta.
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

// ExisteAdjunto indica si un destino (p. ej. de ![[foto.png]]) coincide con un
// archivo no-md, por ruta relativa completa o por nombre de archivo.
func (b *Boveda) ExisteAdjunto(destino string) bool {
	destino = strings.TrimSpace(destino)
	for _, a := range b.Adjuntos {
		if a == destino || strings.HasSuffix(a, "/"+destino) {
			return true
		}
	}
	return false
}
