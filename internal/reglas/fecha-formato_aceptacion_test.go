package reglas

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

const reglaFechaFormato = "fecha-formato"

func avisoFecha(ruta string, linea int, prop, valor string) Aviso {
	return Aviso{reglaFechaFormato, ruta, linea, prop + ": fecha no válida: " + valor}
}

// revisarNotas crea una bóveda temporal con las notas (ruta → contenido), ejecuta
// la regla fecha-formato y devuelve los avisos ordenados por ruta.
func revisarNotas(t *testing.T, notas map[string]string) []Aviso {
	t.Helper()
	dir := t.TempDir()
	for ruta, contenido := range notas {
		p := filepath.Join(dir, filepath.FromSlash(ruta))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := boveda.Cargar(dir)
	if err != nil {
		t.Fatalf("cargando bóveda: %v", err)
	}
	for _, r := range Todas() {
		if r.ID() == reglaFechaFormato {
			got := r.Revisar(b)
			sort.SliceStable(got, func(i, j int) bool { return got[i].Ruta < got[j].Ruta })
			return got
		}
	}
	t.Fatalf("regla %q no registrada", reglaFechaFormato)
	return nil
}

func nota(frontmatter string) string {
	return "---\n" + frontmatter + "---\n\nTexto.\n"
}

// CA-1: fechas válidas o propiedades vacías → 0 avisos.
func TestAceptacionFechaFormatoValidas(t *testing.T) {
	got := revisarNotas(t, map[string]string{
		"completa.md": nota("creada: 2026-11-20\nfecha: 2026-11-20\ninicio: 2026-11-20\nfecha_limite: 2026-11-20\nactualizada: 2026-11-20\ncapturada: 2026-11-20\n"),
		"vacias.md":   nota("creada:\nfecha:\ninicio:\nfecha_limite:\nactualizada:\ncapturada:\n"),
	})
	if len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}

// CA-2: tres fechas inválidas → 3 avisos con su línea.
func TestAceptacionFechaFormatoInvalidas(t *testing.T) {
	got := revisarNotas(t, map[string]string{
		"malas.md": nota("creada: 2026-1-5\nfecha: 20/11/2026\ninicio: 2026-02-30\n"),
	})
	want := []Aviso{
		avisoFecha("malas.md", 2, "creada", "2026-1-5"),
		avisoFecha("malas.md", 3, "fecha", "20/11/2026"),
		avisoFecha("malas.md", 4, "inicio", "2026-02-30"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}

// CA-3: semana válida → 0; 2026-47, 2026-W00 y 2026-W54 → 1 aviso cada una.
func TestAceptacionFechaFormatoSemana(t *testing.T) {
	got := revisarNotas(t, map[string]string{
		"ok.md":    nota("semana: 2026-W47\n"),
		"sin-w.md": nota("semana: 2026-47\n"),
		"w00.md":   nota("semana: 2026-W00\n"),
		"w54.md":   nota("semana: 2026-W54\n"),
	})
	want := []Aviso{
		avisoFecha("sin-w.md", 2, "semana", "2026-47"),
		avisoFecha("w00.md", 2, "semana", "2026-W00"),
		avisoFecha("w54.md", 2, "semana", "2026-W54"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}

// CA-4: propiedad fuera de la lista y fecha rara en el cuerpo → 0 avisos.
func TestAceptacionFechaFormatoIgnoradas(t *testing.T) {
	got := revisarNotas(t, map[string]string{
		"otra.md": "---\nestado: 20/11/2026\n---\n\nEscrito el 2026-1-5.\n",
	})
	if len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}

// CA-5: notas bajo `08 Sistema/` y `10 Fuentes/` → 0 avisos.
func TestAceptacionFechaFormatoExcluidas(t *testing.T) {
	fm := nota("creada: 2026-02-30\nsemana: 2026-47\n")
	got := revisarNotas(t, map[string]string{
		"08 Sistema/nota.md": fm,
		"10 Fuentes/nota.md": fm,
	})
	if len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}
