package reglas

import (
	"reflect"
	"testing"
)

func TestEnlaceRoto(t *testing.T) {
	casos := []struct {
		nombre, carpeta string
		want            []Aviso
	}{
		{"CA-1 destinos existentes", "enlace-roto/ca1", nil},
		{"CA-2 nota inexistente", "enlace-roto/ca2", []Aviso{
			{"enlace-roto", "dos.md", 3, "enlace a nota inexistente: A"},
			{"enlace-roto", "dos.md", 3, "enlace a nota inexistente: B"},
			{"enlace-roto", "uno.md", 3, "enlace a nota inexistente: Inexistente"},
		}},
		{"CA-3 adjuntos", "enlace-roto/ca3", []Aviso{
			{"enlace-roto", "mal.md", 2, "adjunto inexistente: otra.png"},
			{"enlace-roto", "mal.md", 3, "adjunto inexistente: doc.pdf"},
		}},
		{"CA-4 propia nota y código", "enlace-roto/ca4", nil},
		{"CA-5 orígenes omitidos", "enlace-roto/ca5", nil},
		{"CA-6 nota con punto en el nombre", "enlace-roto/ca6", nil},
		{"CA-7 wikilink en tabla con barra escapada", "enlace-roto/ca7", nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := revisarEjemplo(t, "enlace-roto", c.carpeta)
			if len(got) == 0 && len(c.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("avisos = %+v\nquiero  %+v", got, c.want)
			}
		})
	}
}
