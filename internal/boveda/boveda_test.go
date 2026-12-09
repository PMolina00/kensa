package boveda

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func escribir(t *testing.T, raiz, ruta, texto string) {
	t.Helper()
	p := filepath.Join(raiz, filepath.FromSlash(ruta))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(texto), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCargarWalksSkipsAndIndexes(t *testing.T) {
	r := t.TempDir()
	escribir(t, r, "a.md", "hola")
	escribir(t, r, "01 Proyectos/b.md", "x")
	escribir(t, r, "09 Adjuntos/foto.png", "png")
	escribir(t, r, ".obsidian/c.md", "x")
	escribir(t, r, ".git/d.md", "x")
	escribir(t, r, ".trash/e.md", "x")
	b, err := Cargar(r)
	if err != nil {
		t.Fatal(err)
	}
	var rutas []string
	for _, n := range b.Notas {
		rutas = append(rutas, n.Ruta)
	}
	if want := []string{"01 Proyectos/b.md", "a.md"}; !reflect.DeepEqual(rutas, want) {
		t.Errorf("notes = %v, want %v", rutas, want)
	}
	if want := []string{"09 Adjuntos/foto.png"}; !reflect.DeepEqual(b.Adjuntos, want) {
		t.Errorf("attachments = %v", b.Adjuntos)
	}
	if b.Resolver("Proyectos/b") == nil || b.Resolver("b.md") == nil || b.Resolver("zz") != nil {
		t.Error("Resolver returned unexpected results")
	}
	if !b.ExisteAdjunto("foto.png") || b.ExisteAdjunto("otra.png") {
		t.Error("ExisteAdjunto returned unexpected results")
	}
}

func TestCargarMissingDir(t *testing.T) {
	if _, err := Cargar(filepath.Join(t.TempDir(), "no-existe")); err == nil {
		t.Error("expected an error for a missing directory")
	}
}

func TestFrontmatter(t *testing.T) {
	casos := []struct {
		nombre, texto string
		tiene, valido bool
		desde         int
		clave         string
		valor         any
		cuerpo        string
	}{
		{"no frontmatter", "hola\nmundo", false, false, 1, "", nil, "hola\nmundo"},
		{"valid", "---\ntipo: tarea\n---\ncuerpo\n", true, true, 4, "tipo", "tarea", "cuerpo"},
		{"date kept as text", "---\nfecha: 2026-1-5\n---\n", true, true, 4, "fecha", "2026-1-5", ""},
		{"empty", "---\n---\nx", true, true, 3, "", nil, "x"},
		{"broken YAML", "---\ntipo: [a\n---\nx", true, false, 4, "", nil, "x"},
		{"unclosed", "---\ntipo: a\nx", true, false, 2, "", nil, "tipo: a\nx"},
		{"CRLF and BOM", "\ufeff---\r\ntipo: a\r\n---\r\nz\r\n", true, true, 4, "tipo", "a", "z"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			n := nuevaNota("n.md", c.texto)
			if n.TieneFrontmatter != c.tiene || n.FrontmatterValido != c.valido || n.CuerpoDesde != c.desde {
				t.Errorf("has=%v valid=%v bodyFrom=%d", n.TieneFrontmatter, n.FrontmatterValido, n.CuerpoDesde)
			}
			if c.clave != "" && n.Frontmatter[c.clave] != c.valor {
				t.Errorf("%s = %v, want %v", c.clave, n.Frontmatter[c.clave], c.valor)
			}
			if n.Cuerpo != c.cuerpo {
				t.Errorf("body = %q, want %q", n.Cuerpo, c.cuerpo)
			}
		})
	}
}

func TestLinks(t *testing.T) {
	texto := "[[A]] y [[B|alias]]\n" +
		"![[img.png]] [[C#Título]]\n" +
		"`[[inline]]`\n" +
		"```\n[[bloque]]\n```\n" +
		"[[D#H|al]]"
	n := nuevaNota("n.md", texto)
	want := []Enlace{
		{Destino: "A", Linea: 1},
		{Destino: "B", Alias: "alias", Linea: 1},
		{Destino: "img.png", Incrustado: true, Linea: 2},
		{Destino: "C", Encabezado: "Título", Linea: 2},
		{Destino: "D", Encabezado: "H", Alias: "al", Linea: 7},
	}
	if !reflect.DeepEqual(n.Enlaces, want) {
		t.Errorf("links = %+v\nwant    %+v", n.Enlaces, want)
	}
}

func TestCargarSkipsHiddenDirs(t *testing.T) {
	r := t.TempDir()
	escribir(t, r, "a.md", "x")
	escribir(t, r, ".claude/skills/s.md", "x")
	escribir(t, r, "01 Proyectos/.privada/p.md", "x")
	escribir(t, r, ".hidden/foto.png", "png")
	b, err := Cargar(r)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Notas) != 1 || b.Notas[0].Ruta != "a.md" || len(b.Adjuntos) != 0 {
		t.Errorf("notes=%d attachments=%v, want only a.md", len(b.Notas), b.Adjuntos)
	}
}

func TestLinkInTableWithEscapedPipe(t *testing.T) {
	texto := "| a | b |\n|---|---|\n| [[Destino\\|alias]] | [[Otro#Sec\\|x]] |\n"
	n := nuevaNota("t.md", texto)
	if len(n.Enlaces) != 2 {
		t.Fatalf("links = %+v", n.Enlaces)
	}
	if e := n.Enlaces[0]; e.Destino != "Destino" || e.Alias != "alias" {
		t.Errorf("link 0 = %+v", e)
	}
	if e := n.Enlaces[1]; e.Destino != "Otro" || e.Encabezado != "Sec" || e.Alias != "x" {
		t.Errorf("link 1 = %+v", e)
	}
}
