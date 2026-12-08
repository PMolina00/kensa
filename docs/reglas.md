# Reglas obligatorias para quien implemente una historia

1. Toca **solo los archivos declarados** en la historia. Normalmente: `internal/reglas/<id>.go`, `internal/reglas/<id>_test.go` y `internal/reglas/testdata/<id>/`.
2. **Un test por criterio de aceptación y nada más.** Usa `revisarEjemplo` y una tabla corta.
3. **Presupuesto** (sin contar tests / tests): XS ≈ 40 líneas de código y 40 de tests; S ≈ 200 y 150.
4. **Sin refactores ajenos**: no reformatees, renombres ni muevas código que la historia no pida.
5. **Sin dependencias nuevas** (ni en `go.mod` ni en `go.sum`).
6. **Mensajes en español**, claros y accionables; comentarios y nombres también en español.
7. **No modifiques** `internal/reglas/registro.go`, `internal/boveda` ni `internal/informe` salvo que la historia lo diga expresamente.
8. Sigue el contrato de `docs/arquitectura.md`: determinista, solo lectura, sin estado global salvo el registro.
9. El id de la regla coincide con el nombre del archivo (`<id>.go`) y con la carpeta de testdata.
10. Antes de entregar: `gofmt -l .` vacío, `go build ./...`, `go vet ./...` y `go test ./...` en verde.
