package reglas

import (
	"path"
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

// extAdjunto son las extensiones que hacen de un destino un adjunto; el resto se resuelve como nota.
var extAdjunto = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true,
	".bmp": true, ".pdf": true, ".mp3": true, ".mp4": true, ".wav": true, ".ogg": true,
	".webm": true, ".mov": true, ".m4a": true, ".zip": true,
}

type enlaceRoto struct{}

func init() { Registrar(enlaceRoto{}) }

func (enlaceRoto) ID() string { return "enlace-roto" }

func (enlaceRoto) Descripcion() string { return "Wikilink cuyo destino no existe" }

func (r enlaceRoto) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if strings.HasPrefix(n.Ruta, "08 Sistema/") || strings.HasPrefix(n.Ruta, "10 Fuentes/") {
			continue
		}
		for _, e := range n.Enlaces {
			if e.Destino == "" {
				continue
			}
			if b.Resolver(e.Destino) != nil || b.ExisteAdjunto(e.Destino) {
				continue
			}
			msg := "enlace a nota inexistente: "
			if extAdjunto[strings.ToLower(path.Ext(e.Destino))] {
				msg = "adjunto inexistente: "
			}
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, e.Linea, msg + e.Destino})
		}
	}
	return avisos
}
