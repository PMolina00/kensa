package informe

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/PMolina00/kensa/internal/reglas"
)

func ejemplo() []reglas.Aviso {
	return []reglas.Aviso{
		{Regla: "b", Ruta: "z.md", Linea: 1, Mensaje: "m3"},
		{Regla: "b", Ruta: "a.md", Linea: 5, Mensaje: "m2"},
		{Regla: "c", Ruta: "a.md", Linea: 2, Mensaje: "m1"},
		{Regla: "a", Ruta: "a.md", Linea: 5, Mensaje: "m0"},
	}
}

func TestTextoOrdenadoConTotal(t *testing.T) {
	var buf bytes.Buffer
	if err := Texto(&buf, ejemplo()); err != nil {
		t.Fatal(err)
	}
	want := "a.md:2: [c] m1\na.md:5: [a] m0\na.md:5: [b] m2\nz.md:1: [b] m3\nTotal: 4 warnings\n"
	if buf.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", buf.String(), want)
	}
}

func TestTextoSinAvisos(t *testing.T) {
	var buf bytes.Buffer
	_ = Texto(&buf, nil)
	if buf.String() != "Total: 0 warnings\n" {
		t.Errorf("salida = %q", buf.String())
	}
}

func avisosDeReglas(ids ...string) []reglas.Aviso {
	var av []reglas.Aviso
	for _, id := range ids {
		av = append(av, reglas.Aviso{Regla: id, Ruta: "n.md", Linea: 1, Mensaje: "m"})
	}
	return av
}

func TestResumenTexto(t *testing.T) {
	casos := []struct {
		avisos []reglas.Aviso
		want   string
	}{
		{avisosDeReglas("b", "c", "a", "b", "a", "b", "a"), "a 3\nb 3\nc 1\nTotal: 7 warnings\n"},
		{nil, "Total: 0 warnings\n"},
	}
	for _, c := range casos {
		var buf bytes.Buffer
		if err := ResumenTexto(&buf, c.avisos); err != nil {
			t.Fatal(err)
		}
		if buf.String() != c.want {
			t.Errorf("salida = %q, quiero %q", buf.String(), c.want)
		}
	}
}

func TestResumenJSON(t *testing.T) {
	casos := []struct {
		avisos []reglas.Aviso
		want   map[string]any
	}{
		{avisosDeReglas("b", "c", "a", "b", "a", "b", "a"),
			map[string]any{"reglas": map[string]any{"a": 3.0, "b": 3.0, "c": 1.0}, "total": 7.0}},
		{nil, map[string]any{"reglas": map[string]any{}, "total": 0.0}},
	}
	for _, c := range casos {
		var buf bytes.Buffer
		if err := ResumenJSON(&buf, c.avisos); err != nil {
			t.Fatal(err)
		}
		var got map[string]any
		if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("JSON = %s, quiero %v", buf.String(), c.want)
		}
	}
}

func TestJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := JSON(&buf, ejemplo()); err != nil {
		t.Fatal(err)
	}
	var got []reglas.Aviso
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || !reflect.DeepEqual(got[0], reglas.Aviso{Regla: "c", Ruta: "a.md", Linea: 2, Mensaje: "m1"}) {
		t.Errorf("JSON inesperado: %s", buf.String())
	}
	buf.Reset()
	_ = JSON(&buf, nil)
	if buf.String() != "[]\n" {
		t.Errorf("sin avisos = %q, quiero []", buf.String())
	}
}
