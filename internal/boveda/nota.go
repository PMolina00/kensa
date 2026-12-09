package boveda

import (
	"path"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Enlace is a wikilink found in a note.
type Enlace struct {
	Destino    string // note name or path, without alias or heading
	Alias      string // text after "|", if any
	Encabezado string // text after "#", if any
	Incrustado bool   // true for ![[...]]
	Linea      int    // 1-based line in the file
}

// Nota is a .md file of the vault.
type Nota struct {
	Ruta   string // relative to the root, with "/"
	Nombre string // file name without extension
	// Frontmatter holds the YAML properties. Unquoted dates are kept as the
	// text that was written. It is nil when absent or unparsable.
	Frontmatter       map[string]any
	TieneFrontmatter  bool // the file starts with a "---" block
	FrontmatterValido bool // the block parsed as a YAML mapping
	Cuerpo            string
	CuerpoDesde       int      // file line where Cuerpo starts (1 without frontmatter)
	Lineas            []string // every line of the file, without the trailing newline
	Enlaces           []Enlace // outside code blocks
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
	if fin < 0 { // unclosed: everything after the opening line is body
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
	if nodo.Kind == 0 { // empty block
		return map[string]any{}, true
	}
	m, ok := convertir(&nodo).(map[string]any)
	return m, ok
}

// convertir turns a YAML node into Go values, keeping dates as text.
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

// extraerEnlaces finds wikilinks, skipping fenced and inline code.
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
				// Inside a Markdown table the alias is written [[note\|alias]]:
				// the backslash escapes the table pipe and is not part of the target.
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
