// Package informe formats warnings as readable text or JSON.
package informe

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"

	"github.com/PMolina00/kensa/internal/reglas"
)

// Ordenar sorts warnings by path, line and rule, then by message.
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

// Texto writes one "path:line: [rule] message" line per warning and a total line.
func Texto(w io.Writer, avisos []reglas.Aviso) error {
	Ordenar(avisos)
	for _, a := range avisos {
		if _, err := fmt.Fprintf(w, "%s:%d: [%s] %s\n", a.Ruta, a.Linea, a.Regla, a.Mensaje); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, total(len(avisos)))
	return err
}

// total formats the closing line with the right singular or plural.
func total(n int) string {
	if n == 1 {
		return "Total: 1 warning\n"
	}
	return fmt.Sprintf("Total: %d warnings\n", n)
}

func contar(avisos []reglas.Aviso) map[string]int {
	cuentas := map[string]int{}
	for _, a := range avisos {
		cuentas[a.Regla]++
	}
	return cuentas
}

// ResumenTexto writes "rule n" for each rule with warnings (most first, ties
// by id) and a final total line.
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
	_, err := io.WriteString(w, total(len(avisos)))
	return err
}

// ResumenJSON writes {"reglas": {id: n}, "total": n}; "reglas" is never null.
func ResumenJSON(w io.Writer, avisos []reglas.Aviso) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		Reglas map[string]int `json:"reglas"`
		Total  int            `json:"total"`
	}{contar(avisos), len(avisos)})
}

// JSON writes the warnings as a JSON array (an empty array when there are
// none, never null).
func JSON(w io.Writer, avisos []reglas.Aviso) error {
	Ordenar(avisos)
	if avisos == nil {
		avisos = []reglas.Aviso{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(avisos)
}
