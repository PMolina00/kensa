package reglas

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

// avisosEnlaceRoto crea una bóveda temporal con los archivos dados (ruta -> contenido),
// ejecuta la regla enlace-roto y devuelve los avisos ordenados por ruta y línea.
func avisosEnlaceRoto(t *testing.T, archivos map[string]string) []Aviso {
	t.Helper()
	dir := t.TempDir()
	for ruta, contenido := range archivos {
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
		if r.ID() == "enlace-roto" {
			got := r.Revisar(b)
			sort.SliceStable(got, func(i, j int) bool {
				if got[i].Ruta != got[j].Ruta {
					return got[i].Ruta < got[j].Ruta
				}
				return got[i].Linea < got[j].Linea
			})
			return got
		}
	}
	t.Fatal("regla enlace-roto no registrada")
	return nil
}

func comparaAvisos(t *testing.T, got, want []Aviso) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}

const destinos = "# X\n"

func TestEnlaceRotoCA1ExistentesSinAvisos(t *testing.T) {
	got := avisosEnlaceRoto(t, map[string]string{
		"Nota.md":             destinos,
		"01 Proyectos/X.md":   destinos,
		"10 Fuentes/Libro.md": destinos,
		"origen.md":           "# Origen\n[[Nota]]\n[[Nota|alias]]\n[[Nota#Encabezado]]\n[[01 Proyectos/X]]\n[[Libro]]\n",
	})
	comparaAvisos(t, got, nil)
}

func TestEnlaceRotoCA2NotaInexistente(t *testing.T) {
	got := avisosEnlaceRoto(t, map[string]string{
		"uno.md": "# Uno\n\n[[Inexistente]]\n",
		"dos.md": "# Dos\n\n[[A]] y [[B]]\n",
	})
	want := []Aviso{
		{"enlace-roto", "dos.md", 3, "enlace a nota inexistente: A"},
		{"enlace-roto", "dos.md", 3, "enlace a nota inexistente: B"},
		{"enlace-roto", "uno.md", 3, "enlace a nota inexistente: Inexistente"},
	}
	comparaAvisos(t, got, want)
}

func TestEnlaceRotoCA3Adjuntos(t *testing.T) {
	got := avisosEnlaceRoto(t, map[string]string{
		"foto.png": "x",
		"bien.md":  "# Bien\n![[foto.png]]\n",
		"mal.md":   "# Mal\n![[otra.png]]\n[[doc.pdf]]\n",
	})
	want := []Aviso{
		{"enlace-roto", "mal.md", 2, "adjunto inexistente: otra.png"},
		{"enlace-roto", "mal.md", 3, "adjunto inexistente: doc.pdf"},
	}
	comparaAvisos(t, got, want)
}

func TestEnlaceRotoCA4PropiaNotaYBloqueDeCodigo(t *testing.T) {
	got := avisosEnlaceRoto(t, map[string]string{
		"a.md": "# A\n## Sección\n[[#Sección]]\n```\n[[Inexistente]]\n```\n",
	})
	comparaAvisos(t, got, nil)
}

func TestEnlaceRotoCA5OrigenesOmitidos(t *testing.T) {
	got := avisosEnlaceRoto(t, map[string]string{
		"08 Sistema/s.md": "# S\n[[Inexistente]]\n",
		"10 Fuentes/f.md": "# F\n[[Inexistente]]\n",
	})
	comparaAvisos(t, got, nil)
}
