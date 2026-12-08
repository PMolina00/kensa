package reglas

import (
	"sort"
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

type nombreDuplicado struct{}

func init() { Registrar(nombreDuplicado{}) }

func (nombreDuplicado) ID() string { return "nombre-duplicado" }

func (nombreDuplicado) Descripcion() string {
	return "Notas con el mismo nombre en carpetas distintas"
}

func (r nombreDuplicado) Revisar(b *boveda.Boveda) []Aviso {
	grupos := map[string][]string{}
	for _, n := range b.Notas {
		k := strings.ToLower(n.Nombre)
		grupos[k] = append(grupos[k], n.Ruta)
	}
	var avisos []Aviso
	for _, n := range b.Notas {
		rutas := grupos[strings.ToLower(n.Nombre)]
		if len(rutas) < 2 {
			continue
		}
		var otras []string
		for _, o := range rutas {
			if o != n.Ruta {
				otras = append(otras, o)
			}
		}
		sort.Strings(otras)
		avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, "nombre repetido en: " + strings.Join(otras, ", ")})
	}
	sort.SliceStable(avisos, func(i, j int) bool { return avisos[i].Ruta < avisos[j].Ruta })
	return avisos
}
