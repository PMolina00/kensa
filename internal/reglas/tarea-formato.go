package reglas

import (
	"strings"
	"time"

	"github.com/PMolina00/kensa/internal/boveda"
)

// tarea-formato revisa las tareas del cuerpo: fecha 📅 válida y texto.
type tareaFormato struct{}

func init() { Registrar(tareaFormato{}) }

func (tareaFormato) ID() string { return "tarea-formato" }

func (tareaFormato) Descripcion() string { return "Tareas sin fecha, con fecha no válida o sin texto" }

func (r tareaFormato) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if strings.HasPrefix(n.Ruta, "07 Archivo/") || strings.HasPrefix(n.Ruta, "08 Sistema/") ||
			strings.HasPrefix(n.Ruta, "10 Fuentes/") {
			continue
		}
		enCodigo := false
		for i := n.CuerpoDesde - 1; i < len(n.Lineas); i++ {
			linea := strings.TrimLeft(n.Lineas[i], " \t")
			if strings.HasPrefix(linea, "```") {
				enCodigo = !enCodigo
				continue
			}
			if enCodigo {
				continue
			}
			pendiente := strings.HasPrefix(linea, "- [ ] ")
			if !pendiente && !strings.HasPrefix(linea, "- [x] ") {
				continue
			}
			for _, msg := range revisarTarea(linea[len("- [ ] "):], pendiente) {
				avisos = append(avisos, Aviso{r.ID(), n.Ruta, i + 1, msg})
			}
		}
	}
	return avisos
}

// revisarTarea devuelve los mensajes de una tarea (sin su marcador).
func revisarTarea(resto string, pendiente bool) []string {
	var msgs []string
	var texto strings.Builder
	fechas := 0
	for {
		i := strings.Index(resto, "📅")
		if i < 0 {
			texto.WriteString(resto)
			break
		}
		texto.WriteString(resto[:i])
		resto = strings.TrimLeft(resto[i+len("📅"):], " ")
		valor := resto
		if j := strings.IndexByte(resto, ' '); j >= 0 {
			valor, resto = resto[:j], resto[j:]
		} else {
			resto = ""
		}
		fechas++
		if _, err := time.Parse("2006-01-02", valor); err != nil {
			msgs = append(msgs, "fecha de tarea no válida: "+valor)
		}
	}
	if pendiente && fechas == 0 {
		msgs = append(msgs, "tarea sin fecha")
	}
	if pendiente && strings.TrimSpace(texto.String()) == "" {
		msgs = append(msgs, "tarea sin texto")
	}
	return msgs
}
