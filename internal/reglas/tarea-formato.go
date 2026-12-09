package reglas

import (
	"strings"
	"time"

	"github.com/PMolina00/kensa/internal/boveda"
)

type tareaFormato struct{}

func init() { Registrar(tareaFormato{}) }

func (tareaFormato) ID() string { return "tarea-formato" }

func (tareaFormato) Descripcion() string {
	return "Tasks without a date, with an invalid date, or without text"
}

func (r tareaFormato) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if strings.HasPrefix(n.Ruta, "07 Archivo/") || excluida(n) {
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

// revisarTarea returns the warnings for one task, given its text without the
// checkbox marker.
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
			msgs = append(msgs, "invalid task date: "+valor)
		}
	}
	if pendiente && fechas == 0 {
		msgs = append(msgs, "task has no due date")
	}
	if pendiente && strings.TrimSpace(texto.String()) == "" {
		msgs = append(msgs, "task has no text")
	}
	return msgs
}
