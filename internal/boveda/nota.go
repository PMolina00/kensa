package boveda

import (
	"path"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Enlace es un wikilink extraído de una nota.
type Enlace struct {
	Destino    string // nombre o ruta de la nota, sin alias ni encabezado
	Alias      string // texto tras "|", si lo hay
	Encabezado string // texto tras "#", si lo hay
	Incrustado bool   // true para ![[...]]
	Linea      int    // línea del archivo (empieza en 1)
}

// Nota es un archivo .md de la bóveda.
type Nota struct {
	Ruta   string // relativa a la raíz, con "/"
	Nombre string // nombre del archivo sin extensión
	// Frontmatter son las propiedades YAML. Las fechas sin comillas se
	// conservan como texto tal cual se escribieron. Es nil si no hay o no se
	// pudo parsear.
	Frontmatter       map[string]any
	TieneFrontmatter  bool // el archivo empieza con un bloque "---"
	FrontmatterValido bool // el bloque se pudo parsear como mapa YAML
	Cuerpo            string
	CuerpoDesde       int      // línea del archivo donde empieza Cuerpo (1 si no hay frontmatter)
	Lineas            []string // todas las líneas del archivo, sin salto final
	Enlaces           []Enlace // fuera de bloques de código
}

var (
	reEnlace  = regexp.MustCompile(`(!?)\[\[([^\[\]\n]+)\]\]`)
	reCodigo  = regexp.MustCompile("`[^`\n]*`")
	reValla   = regexp.MustCompile("^\\s*(```|~~~)")
	reLimiteF = regexp.MustCompile(`^---\s*$`)
)

func nuevaNota(ruta, texto string) *Nota {
	texto = strings.TrimPrefix(texto, "\ufeff")
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	n := &Nota{
		Ruta:        ruta,
		Nombre:      strings.TrimSuffix(path.Base(ruta), path.Ext(ruta)),
		CuerpoDesde: 1,
	}
	if texto != "" {
		n.Lineas = strings.Split(strings.TrimSuffix(texto, "\n"), "\n")
	}
	n.separarFrontmatter()
	n.extraerEnlaces()
	return n
}

// separarFrontmatter rellena Frontmatter y Cuerpo.
func (n *Nota) separarFrontmatter() {
	if len(n.Lineas) == 0 || !reLimiteF.MatchString(n.Lineas[0]) {
		n.Cuerpo = strings.Join(n.Lineas, "\n")
		return
	}
	n.TieneFrontmatter = true
	fin := -1
	for i := 1; i < len(n.Lineas); i++ {
		if reLimiteF.MatchString(n.Lineas[i]) {
			fin = i
			break
		}
	}
	if fin < 0 { // sin cierre: todo lo demás se trata como cuerpo
		n.Cuerpo = strings.Join(n.Lineas[1:], "\n")
		n.CuerpoDesde = 2
		return
	}
	n.Cuerpo = strings.Join(n.Lineas[fin+1:], "\n")
	n.CuerpoDesde = fin + 2
	n.Frontmatter, n.FrontmatterValido = parsearYAML(strings.Join(n.Lineas[1:fin], "\n"))
}

func parsearYAML(texto string) (map[string]any, bool) {
	var nodo yaml.Node
	if err := yaml.Unmarshal([]byte(texto), &nodo); err != nil {
		return nil, false
	}
	if nodo.Kind == 0 { // bloque vacío
		return map[string]any{}, true
	}
	m, ok := convertir(&nodo).(map[string]any)
	return m, ok
}

// convertir pasa un nodo YAML a valores Go, dejando las fechas como texto.
func convertir(n *yaml.Node) any {
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) == 0 {
			return nil
		}
		return convertir(n.Content[0])
	case yaml.AliasNode:
		return convertir(n.Alias)
	case yaml.MappingNode:
		m := map[string]any{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			m[n.Content[i].Value] = convertir(n.Content[i+1])
		}
		return m
	case yaml.SequenceNode:
		l := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			l = append(l, convertir(c))
		}
		return l
	}
	if n.Tag == "!!timestamp" {
		return n.Value
	}
	var v any
	if err := n.Decode(&v); err != nil {
		return n.Value
	}
	return v
}

// extraerEnlaces busca wikilinks ignorando bloques e inline de código.
func (n *Nota) extraerEnlaces() {
	enCodigo := false
	for i, linea := range n.Lineas {
		if reValla.MatchString(linea) {
			enCodigo = !enCodigo
			continue
		}
		if enCodigo {
			continue
		}
		linea = reCodigo.ReplaceAllString(linea, "")
		for _, m := range reEnlace.FindAllStringSubmatch(linea, -1) {
			e := Enlace{Incrustado: m[1] == "!", Linea: i + 1}
			resto := m[2]
			if j := strings.Index(resto, "|"); j >= 0 {
				e.Alias = strings.TrimSpace(resto[j+1:])
				resto = resto[:j]
				// En una tabla Markdown el alias se escribe [[nota\|alias]]: la
				// barra invertida escapa la barra de la tabla, no es del destino.
				resto = strings.TrimSuffix(strings.TrimSpace(resto), "\\")
			}
			if j := strings.Index(resto, "#"); j >= 0 {
				e.Encabezado = strings.TrimSpace(resto[j+1:])
				resto = resto[:j]
			}
			e.Destino = strings.TrimSpace(resto)
			n.Enlaces = append(n.Enlaces, e)
		}
	}
}
