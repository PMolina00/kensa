package informe

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/PMolina00/kensa/internal/reglas"
)

func avisosResumen() []reglas.Aviso {
	var av []reglas.Aviso
	for _, id := range []string{"b", "c", "a", "b", "a", "b", "a"} {
		av = append(av, reglas.Aviso{Regla: id, Ruta: "n.md", Linea: 1, Mensaje: "mensaje-largo"})
	}
	return av
}

func TestAceptacionResumenTextoCA6(t *testing.T) { // CA-6
	var buf bytes.Buffer
	if err := ResumenTexto(&buf, avisosResumen()); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "mensaje-largo") || strings.Contains(buf.String(), "n.md") {
		t.Errorf("no debe listar avisos: %q", buf.String())
	}
	lineas := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lineas) != 4 {
		t.Fatalf("filas = %d, quiero 4: %q", len(lineas), buf.String())
	}
	for i, par := range [][2]string{{"a", "3"}, {"b", "3"}, {"c", "1"}} {
		campos := strings.Fields(lineas[i])
		if !contiene(campos, par[0]) || !contiene(campos, par[1]) {
			t.Errorf("fila %d = %q, quiero regla %s con %s", i, lineas[i], par[0], par[1])
		}
	}
	if !contiene(strings.Fields(lineas[3]), "7") {
		t.Errorf("fila total = %q", lineas[3])
	}

	buf.Reset()
	_ = ResumenTexto(&buf, nil)
	vacio := strings.Fields(buf.String())
	if !contiene(vacio, "0") || strings.Count(strings.TrimSpace(buf.String()), "\n") != 0 {
		t.Errorf("sin avisos = %q, quiero solo el total con 0", buf.String())
	}
}

func contiene(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func TestAceptacionResumenJSONCA7(t *testing.T) { // CA-7
	casos := []struct {
		avisos []reglas.Aviso
		want   string
	}{
		{avisosResumen(), `{"reglas":{"a":3,"b":3,"c":1},"total":7}`},
		{nil, `{"reglas":{},"total":0}`},
	}
	for _, c := range casos {
		var buf bytes.Buffer
		if err := ResumenJSON(&buf, c.avisos); err != nil {
			t.Fatal(err)
		}
		var got, want map[string]any
		if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
			t.Fatalf("JSON inválido %q: %v", buf.String(), err)
		}
		_ = json.Unmarshal([]byte(c.want), &want)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("JSON = %s, quiero %s", buf.String(), c.want)
		}
	}
}
