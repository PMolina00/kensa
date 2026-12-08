# Historias de kensa

Cada historia es el texto de un pedido de Shiki. Estado: todas pendientes (20/11/2026). Al terminar una, márcala aquí.

Preámbulo común (va al principio de cada pedido):

> Antes de empezar lee docs/reglas.md, docs/arquitectura.md y docs/convenciones-boveda.md. Copia el patrón de internal/reglas/nota-vacia.go y su test (usa `revisarEjemplo`). Salvo que se diga otra cosa, la regla ignora las notas bajo `08 Sistema/` y `10 Fuentes/`, y cada aviso lleva la línea del archivo donde está el problema (1 si afecta a toda la nota).

## K-01 frontmatter-ausente (XS; depende de: ninguna)

Objetivo: regla `frontmatter-ausente` que avisa de las notas sin frontmatter («la nota no tiene frontmatter») y de las que lo tienen pero no se puede leer, incluido el frontmatter sin cierre («el frontmatter no es YAML válido»).
Criterios de aceptación: nota sin frontmatter → 1 aviso; frontmatter sin cierre `---` → 1 aviso con el segundo mensaje; YAML inválido → 1 aviso con el segundo mensaje; nota con frontmatter válido → ninguno; nota bajo `08 Sistema/` sin frontmatter → ninguno.
Toca: internal/reglas/frontmatter-ausente.go, internal/reglas/frontmatter-ausente_test.go, internal/reglas/testdata/frontmatter-ausente/.
Fuera de alcance: validar propiedades o valores.

## K-02 tipo-invalido (XS; depende de: ninguna)

Objetivo: regla `tipo-invalido` para notas con frontmatter válido: avisa si falta `tipo` («falta la propiedad tipo») o si su valor no está en la lista de docs/convenciones-boveda.md («tipo desconocido: <valor>»). La línea del aviso es la de `tipo:` cuando existe.
Criterios de aceptación: sin `tipo` → aviso en la línea 1; `tipo: proyeto` → aviso con el valor y la línea de la propiedad; cada uno de los tipos válidos → ninguno (tabla); `tipo` vacío → «falta la propiedad tipo»; nota sin frontmatter → ninguno (eso es de otra regla).
Toca: internal/reglas/tipo-invalido.go, internal/reglas/tipo-invalido_test.go, internal/reglas/testdata/tipo-invalido/.
Fuera de alcance: propiedades por tipo, `estado`.

## K-03 nombre-invalido (XS; depende de: ninguna)

Objetivo: regla `nombre-invalido` que avisa de las notas cuyo nombre (sin carpeta ni extensión) contiene alguno de `\ : * ? " < > |`, o empieza o termina por espacio o punto. Mensaje: «nombre con carácter no permitido: <carácter>» o «el nombre empieza o termina por espacio o punto». No excluye ninguna carpeta.
Criterios de aceptación: los tests construyen la `Boveda` en memoria (esos nombres no se pueden crear como archivo en Windows): un caso por carácter prohibido (tabla); nombre que termina en punto → aviso; nombre normal con tildes, guiones y espacios interiores → ninguno; una nota con dos caracteres prohibidos → un solo aviso, con el primero.
Toca: internal/reglas/nombre-invalido.go, internal/reglas/nombre-invalido_test.go.
Fuera de alcance: renombrar archivos; nombres de carpetas.

## K-04 fecha-formato (XS; depende de: ninguna)

Objetivo: regla `fecha-formato` que comprueba en el frontmatter las propiedades `creada`, `fecha`, `inicio`, `fecha_limite`, `actualizada` y `capturada`: si tienen valor, debe ser una fecha real con formato `YYYY-MM-DD`; y `semana` debe tener formato `GGGG-Www` (semana 01 a 53). Mensaje: «<propiedad>: fecha no válida: <valor>».
Criterios de aceptación: `2026-11-20` → ninguno; `2026-1-5`, `20/11/2026` y `2026-02-30` → aviso cada una, en la línea de la propiedad; propiedad vacía → ninguno; `semana: 2026-W47` → ninguno y `semana: 2026-47` → aviso; propiedad que no es de la lista con un valor raro → ninguno.
Toca: internal/reglas/fecha-formato.go, internal/reglas/fecha-formato_test.go, internal/reglas/testdata/fecha-formato/.
Fuera de alcance: fechas en el cuerpo de la nota.

## K-05 nombre-duplicado (XS; depende de: ninguna)

Objetivo: regla `nombre-duplicado` que avisa cuando dos o más notas comparten nombre en carpetas distintas (sin distinguir mayúsculas), porque sus wikilinks son ambiguos. Un aviso por cada nota implicada, con mensaje «nombre repetido en: <rutas de las otras, ordenadas y separadas por coma>». No excluye ninguna carpeta.
Criterios de aceptación: dos notas `a/Nota.md` y `b/Nota.md` → 2 avisos, cada uno citando a la otra; `a/nota.md` y `b/Nota.md` → 2 avisos; tres notas iguales → 3 avisos con las otras dos en orden; nombres distintos → ninguno.
Toca: internal/reglas/nombre-duplicado.go, internal/reglas/nombre-duplicado_test.go, internal/reglas/testdata/nombre-duplicado/.
Fuera de alcance: adjuntos duplicados.

## K-06 propiedades-por-tipo (S; depende de: ninguna)

Objetivo: regla `propiedades-por-tipo`: para cada nota con `tipo` conocido, avisa de cada propiedad obligatoria de ese tipo (tabla de docs/convenciones-boveda.md) que no aparece como clave en el frontmatter. Una clave presente con valor vacío es válida. Mensaje: «falta la propiedad <nombre> (tipo <tipo>)», en la línea 1. Los avisos de una nota salen ordenados por nombre de propiedad. Para `recurso` basta con que tenga `estado` y una de `creada` o `capturada`.
Criterios de aceptación: una nota completa de cada tipo → ninguno (tabla con todos los tipos); `tarea` sin `proyecto` ni `creada` → 2 avisos en ese orden; `proyecto` con `area:` vacía → ninguno; `recurso` con `capturada` y sin `creada` → ninguno; `recurso` sin ninguna de las dos → 1 aviso que nombra `creada`; `tipo` desconocido o ausente → ninguno; tipos `area`, `home` y `sistema` → ninguno.
Toca: internal/reglas/propiedades-por-tipo.go, internal/reglas/propiedades-por-tipo_test.go, internal/reglas/testdata/propiedades-por-tipo/.
Fuera de alcance: validar los valores; propiedades de más.

## K-07 estado-invalido (S; depende de: ninguna)

Objetivo: regla `estado-invalido`: para los tipos con lista de estados en docs/convenciones-boveda.md, avisa si `estado` tiene un valor fuera de la lista. Mensaje: «estado no permitido para <tipo>: <valor> (permitidos: <lista separada por comas>)», en la línea de `estado:`. Sin `estado`, o con `estado` vacío, no avisa (eso es de K-06). Los tipos sin lista definida no se validan; `estudio` tampoco.
Criterios de aceptación: un valor válido por cada tipo con lista → ninguno (tabla); `tarea` con `estado: terminado` → aviso con la lista de tarea; `recurso` con `estado: leido` (sin tilde) → aviso; `proyecto` con `estado: Activo` (mayúscula) → aviso; `estudio` con cualquier estado → ninguno; nota sin `tipo` → ninguno.
Toca: internal/reglas/estado-invalido.go, internal/reglas/estado-invalido_test.go, internal/reglas/testdata/estado-invalido/.
Fuera de alcance: corregir o sugerir el valor más parecido.

## K-08 enlace-roto (S; depende de: ninguna)

Objetivo: regla `enlace-roto`: avisa de cada wikilink cuyo destino no existe. `[[Nota]]`, `[[Nota|alias]]` y `[[Nota#Encabezado]]` se resuelven con `Boveda.Resolver`; un destino con extensión que no sea `.md` (`![[foto.png]]`, `[[doc.pdf]]`) se comprueba con `Boveda.ExisteAdjunto`. Los enlaces a un encabezado de la propia nota (`[[#Sección]]`) no se revisan. Mensaje: «enlace a nota inexistente: <destino>» o «adjunto inexistente: <destino>», en la línea del enlace. Las notas de `10 Fuentes/` sí pueden ser destino de un enlace.
Criterios de aceptación: enlace a nota existente, con alias y con encabezado → ninguno; enlace a nota inexistente → aviso en su línea; dos enlaces rotos en la misma línea → 2 avisos; `![[foto.png]]` existente → ninguno e inexistente → aviso de adjunto; `[[#Sección]]` → ninguno; enlace roto dentro de un bloque de código → ninguno; enlace roto en una nota de `08 Sistema/` → ninguno; enlace con carpeta (`[[01 Proyectos/X]]`) a nota existente → ninguno.
Toca: internal/reglas/enlace-roto.go, internal/reglas/enlace-roto_test.go, internal/reglas/testdata/enlace-roto/.
Fuera de alcance: comprobar que el encabezado existe; enlaces Markdown `[texto](url)`.

## K-09 nota-huerfana (S; depende de: ninguna)

Objetivo: regla `nota-huerfana`: avisa de las notas que no tienen ningún enlace saliente a una nota existente y a las que ninguna otra nota enlaza. Un enlace de una nota a sí misma no cuenta. Quedan exentas las notas de `00 Inbox/`, `06 Diario/`, `07 Archivo/`, `08 Sistema/` y `10 Fuentes/`, y las de tipo `home`, `sistema`, `diaria` y `semanal`; sus enlaces sí cuentan como entrada para otras. Mensaje: «nota huérfana: no enlaza a ninguna nota ni recibe enlaces», en la línea 1.
Criterios de aceptación: nota aislada → aviso; nota que solo enlaza a una inexistente → aviso; nota que enlaza a una existente → ninguno; nota sin salientes pero enlazada desde otra → ninguno; nota que solo se enlaza a sí misma → aviso; nota aislada en `00 Inbox/` → ninguno; nota aislada de tipo `diaria` → ninguno; nota enlazada solo desde una nota de `06 Diario/` → ninguno.
Toca: internal/reglas/nota-huerfana.go, internal/reglas/nota-huerfana_test.go, internal/reglas/testdata/nota-huerfana/.
Fuera de alcance: adjuntos sin usar.

## K-10 tarea-formato (S; depende de: ninguna)

Objetivo: regla `tarea-formato` para las tareas del cuerpo (líneas que, tras la sangría, empiezan por `- [ ] ` o `- [x] `, fuera de bloques de código). Avisa si una tarea pendiente (`- [ ]`) no tiene fecha `📅 YYYY-MM-DD` («tarea sin fecha»), si la fecha tras `📅` no es una fecha real con ese formato («fecha de tarea no válida: <valor>»), o si la tarea no tiene texto («tarea sin texto»). Las tareas hechas (`- [x]`) solo se revisan por fecha no válida. Exentas además las notas de `07 Archivo/`.
Criterios de aceptación: `- [ ] Comprar pan 📅 2026-11-25` → ninguno; `- [ ] Comprar pan` → «tarea sin fecha» en su línea; `- [ ] Comprar pan 📅 25/11/2026` → fecha no válida; `- [ ] 📅 2026-11-25` → «tarea sin texto»; `- [x] Hecho` sin fecha → ninguno; `- [x] Hecho 📅 2026-13-01` → fecha no válida; tarea con sangría → se revisa igual; tarea sin fecha dentro de un bloque de código → ninguno; lista normal `- texto` → ninguno.
Toca: internal/reglas/tarea-formato.go, internal/reglas/tarea-formato_test.go, internal/reglas/testdata/tarea-formato/.
Fuera de alcance: otros emojis del plugin Tasks (⏳, 🛫, ✅, 🔁).

## K-11 Filtro por carpeta y resumen por regla (S; depende de: K-01 a K-10)

Objetivo: dos opciones nuevas del CLI. `--carpeta <prefijo>` (repetible) deja solo los avisos cuya ruta empieza por alguno de los prefijos, comparando con `/` y sin distinguir mayúsculas. `--resumen` sustituye la lista por una tabla con el número de avisos por regla, ordenada de más a menos y, a igualdad, por id, con el total al final; con `--formato json` el resumen es un objeto `{"reglas": {"<id>": n}, "total": n}`. El filtro se aplica antes del resumen y antes de decidir el código de salida.
Criterios de aceptación: `--carpeta "01 Proyectos"` sobre una bóveda con avisos en dos carpetas → solo los de esa; dos `--carpeta` → la unión; prefijo que no existe → sin avisos y salida 0; `--resumen` en texto → tabla ordenada y total; `--resumen --formato json` → el objeto indicado; `--resumen` combinado con `--regla` → solo esas reglas.
Toca: cmd/kensa/main.go, cmd/kensa/main_test.go, cmd/kensa/testdata/, internal/informe/informe.go, internal/informe/informe_test.go, README.md.
Fuera de alcance: cambiar ninguna regla; colores; archivo de configuración.
