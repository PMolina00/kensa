// Paquete informe da formato a los avisos: texto legible o JSON.
package informe

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"

	"github.com/PMolina00/kensa/internal/reglas"
)

// Ordenar ordena los avisos por ruta, línea y regla (y mensaje como desempate).
func Ordenar(avisos []reglas.Aviso) {
	sort.SliceStable(avisos, func(i, j int) bool {
		a, b := avisos[i], avisos[j]
		if a.Ruta != b.Ruta {
			return a.Ruta < b.Ruta
		}
		if a.Linea != b.Linea {
			return a.Linea < b.Linea
		}
		if a.Regla != b.Regla {
			return a.Regla < b.Regla
		}
		return a.Mensaje < b.Mensaje
	})
}

// Texto escribe "ruta:línea: [regla] mensaje" por aviso y una línea con el total.
func Texto(w io.Writer, avisos []reglas.Aviso) error {
	Ordenar(avisos)
	for _, a := range avisos {
		if _, err := fmt.Fprintf(w, "%s:%d: [%s] %s\n", a.Ruta, a.Linea, a.Regla, a.Mensaje); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Total: %d avisos\n", len(avisos))
	return err
}

// contar devuelve el número de avisos por id de regla.
func contar(avisos []reglas.Aviso) map[string]int {
	cuentas := map[string]int{}
	for _, a := range avisos {
		cuentas[a.Regla]++
	}
	return cuentas
}

// ResumenTexto escribe "regla n" por regla con avisos (de más a menos y, a
// igualdad, por id) y una línea final con el total.
func ResumenTexto(w io.Writer, avisos []reglas.Aviso) error {
	cuentas := contar(avisos)
	ids := make([]string, 0, len(cuentas))
	for id := range cuentas {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if cuentas[ids[i]] != cuentas[ids[j]] {
			return cuentas[ids[i]] > cuentas[ids[j]]
		}
		return ids[i] < ids[j]
	})
	for _, id := range ids {
		if _, err := fmt.Fprintf(w, "%s %d\n", id, cuentas[id]); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "Total: %d avisos\n", len(avisos))
	return err
}

// ResumenJSON escribe {"reglas": {id: n}, "total": n}; "reglas" nunca es null.
func ResumenJSON(w io.Writer, avisos []reglas.Aviso) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		Reglas map[string]int `json:"reglas"`
		Total  int            `json:"total"`
	}{contar(avisos), len(avisos)})
}

// JSON escribe la lista de avisos como un arreglo JSON (siempre un arreglo,
// vacío si no hay avisos).
func JSON(w io.Writer, avisos []reglas.Aviso) error {
	Ordenar(avisos)
	if avisos == nil {
		avisos = []reglas.Aviso{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(avisos)
}
