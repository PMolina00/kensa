package reglas

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

// avisosTareaFormato escribe una nota en ruta (relativa a una bóveda temporal),
// ejecuta la regla tarea-formato y devuelve sus avisos.
func avisosTareaFormato(t *testing.T, ruta, contenido string) []Aviso {
	t.Helper()
	dir := t.TempDir()
	abs := filepath.Join(dir, filepath.FromSlash(ruta))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := boveda.Cargar(dir)
	if err != nil {
		t.Fatalf("cargando bóveda: %v", err)
	}
	for _, r := range Todas() {
		if r.ID() == "tarea-formato" {
			return r.Revisar(b)
		}
	}
	t.Fatal("regla tarea-formato no registrada")
	return nil
}

func avisoTF(ruta string, linea int, msg string) Aviso {
	return Aviso{"tarea-formato", ruta, linea, msg}
}

func comprobarTF(t *testing.T, nombre string, got, want []Aviso) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: avisos = %+v\nquiero  %+v", nombre, got, want)
	}
}

type casoTF struct {
	nombre    string
	contenido string
	want      []Aviso
}

func ejecutarCasosTF(t *testing.T, ruta string, casos []casoTF) {
	t.Helper()
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			comprobarTF(t, c.nombre, avisosTareaFormato(t, ruta, c.contenido), c.want)
		})
	}
}

// CA-1
func TestTareaFormatoAceptacionCA1(t *testing.T) {
	const r = "notas/n.md"
	ejecutarCasosTF(t, r, []casoTF{
		{"completa", "# T\n\n- [ ] Comprar pan 📅 2026-11-25\n", nil},
		{"sin fecha", "# T\n\n- [ ] Comprar pan\n", []Aviso{avisoTF(r, 3, "tarea sin fecha")}},
		{"sin texto", "# T\n\n- [ ] 📅 2026-11-25\n", []Aviso{avisoTF(r, 3, "tarea sin texto")}},
	})
}

// CA-2
func TestTareaFormatoAceptacionCA2(t *testing.T) {
	const r = "notas/n.md"
	ejecutarCasosTF(t, r, []casoTF{
		{"formato", "# T\n\n- [ ] Comprar pan 📅 25/11/2026\n",
			[]Aviso{avisoTF(r, 3, "fecha de tarea no válida: 25/11/2026")}},
		{"mes 13 hecha", "# T\n\n- [x] Hecho 📅 2026-13-01\n",
			[]Aviso{avisoTF(r, 3, "fecha de tarea no válida: 2026-13-01")}},
		{"30 de febrero", "# T\n\n- [ ] Comprar pan 📅 2026-02-30\n",
			[]Aviso{avisoTF(r, 3, "fecha de tarea no válida: 2026-02-30")}},
	})
}

// CA-3
func TestTareaFormatoAceptacionCA3(t *testing.T) {
	ejecutarCasosTF(t, "notas/n.md", []casoTF{
		{"hecha sin fecha", "# T\n\n- [x] Hecho\n", nil},
	})
}

// CA-4
func TestTareaFormatoAceptacionCA4(t *testing.T) {
	const r = "notas/n.md"
	ejecutarCasosTF(t, r, []casoTF{
		{"sangría", "# T\n\n  - [ ] Comprar pan\n", []Aviso{avisoTF(r, 3, "tarea sin fecha")}},
		{"bloque de código", "# T\n\n```\n- [ ] Comprar pan\n```\n", nil},
		{"lista normal", "# T\n\n- texto\n", nil},
		{"línea con frontmatter", "---\ntipo: nota\n---\n- [ ] Comprar pan\n",
			[]Aviso{avisoTF(r, 4, "tarea sin fecha")}},
	})
}

// CA-5
func TestTareaFormatoAceptacionCA5(t *testing.T) {
	for _, carpeta := range []string{"07 Archivo", "08 Sistema", "10 Fuentes"} {
		t.Run(carpeta, func(t *testing.T) {
			got := avisosTareaFormato(t, carpeta+"/n.md", "# T\n\n- [ ] Comprar pan\n")
			comprobarTF(t, carpeta, got, nil)
		})
	}
}
