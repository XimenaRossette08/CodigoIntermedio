package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

type FaseCompilador struct {
	BaseStr, AlturaStr string
	Base, Altura       float64
	T1, T2, Area       float64
	Tokens             []struct{ Lexema, Tipo, Valor string }
	Sintaxis           []string
	Semantica          []string
	EsValido           bool
	Procesado          bool
}

func main() {
	htmlTemplate := `
	<!DOCTYPE html>
	<html lang="es">
	<head>
		<meta charset="UTF-8">
		<title>Fases del Compilador - Área del Triángulo</title>
		<style>
			:root { --dark: #2d3436; --blue: #0984e3; --red: #d63031; --green: #27ae60; }
			body { font-family: 'Segoe UI', sans-serif; background: #f0f2f5; padding: 20px; display: flex; flex-direction: column; align-items: center; }
			.container { background: white; padding: 30px; border-radius: 15px; box-shadow: 0 10px 25px rgba(0,0,0,0.1); width: 100%; max-width: 950px; }
			
			.form-box { background: #f8f9fa; padding: 20px; border-radius: 10px; display: flex; gap: 15px; justify-content: center; margin-bottom: 25px; border: 1px solid #ddd; }
			input { padding: 12px; border: 2px solid #ccc; border-radius: 6px; width: 140px; }
			button { padding: 12px 25px; background: var(--blue); color: white; border: none; border-radius: 6px; cursor: pointer; font-weight: bold; }

			.header-phase { background: var(--dark); color: white; padding: 8px 15px; border-radius: 4px; margin: 30px 0 15px 0; font-weight: bold; width: fit-content; }

			/* Estilos de Tablas y Listas */
			table { width: 100%; border-collapse: collapse; margin-bottom: 10px; }
			th { background: #eee; padding: 10px; text-align: left; border-bottom: 2px solid var(--blue); }
			td { padding: 8px; border-bottom: 1px solid #eee; }
			.msg-box { padding: 10px; margin-bottom: 5px; border-left: 4px solid; font-size: 0.95em; }
			.sintaxis-box { border-color: var(--blue); background: #e3f2fd; }
			.semantica-box { border-color: var(--green); background: #f1f8e9; }

			/* Árbol AST */
			.tree-area { display: flex; flex-direction: column; align-items: center; padding: 40px 0; background: #fff; border: 1px solid #eee; border-radius: 10px; }
			.tree ul { padding-top: 20px; position: relative; display: flex; justify-content: center; list-style: none; }
			.tree li { text-align: center; position: relative; padding: 20px 5px 0 5px; }
			.tree li::before, .tree li::after { content: ''; position: absolute; top: 0; right: 50%; border-top: 2px solid var(--dark); width: 50%; height: 20px; }
			.tree li::after { right: auto; left: 50%; border-left: 2px solid var(--dark); }
			.tree li:only-child::after, .tree li:only-child::before { display: none; }
			.tree li:only-child { padding-top: 0; }
			.tree li:first-child::before, .tree li:last-child::after { border: 0 none; }
			.tree li:last-child::before { border-right: 2px solid var(--dark); border-radius: 0 5px 0 0; }
			.tree li:first-child::after { border-radius: 5px 0 0 0; }
			.tree ul ul::before { content: ''; position: absolute; top: 0; left: 50%; border-left: 2px solid var(--dark); width: 0; height: 20px; }
			
			.node { border: 2px solid var(--dark); padding: 10px 18px; border-radius: 8px; background: white; display: inline-block; font-weight: bold; position: relative; min-width: 60px; }
			.t-red { position: absolute; top: -25px; left: 0; width: 100%; color: var(--red); font-size: 11px; font-weight: bold; }
			.v-blue { display: block; color: var(--blue); font-size: 13px; margin-top: 4px; }

			.c3d-console { background: #2d3436; color: #55efc4; padding: 20px; border-radius: 8px; font-family: 'Consolas', monospace; }
		</style>
	</head>
	<body>
		<div class="container">
			<h1 style="text-align:center">Analizador de Compiladores Interactivos</h1>
			
			<form method="POST" class="form-box">
				<input type="text" name="base" placeholder="Base" required>
				<input type="text" name="altura" placeholder="Altura" required>
				<button type="submit">Compilar Proceso</button>
			</form>

			{{if .Procesado}}
				<!-- 1. LÉXICO -->
				<div class="header-phase">1. Analizador Léxico (Scanner)</div>
				<table>
					<tr><th>Lexema</th><th>Token</th><th>Valor Almacenado</th></tr>
					{{range .Tokens}}
					<tr><td>{{.Lexema}}</td><td>{{.Tipo}}</td><td style="color:var(--green); font-weight:bold;">{{.Valor}}</td></tr>
					{{end}}
				</table>

				<!-- 2. SINTÁCTICO -->
				<div class="header-phase">2. Analizador Sintáctico (Parser)</div>
				{{range .Sintaxis}}<div class="msg-box sintaxis-box">{{.}}</div>{{end}}

				<!-- 3. SEMÁNTICO -->
				<div class="header-phase">3. Analizador Semántico</div>
				{{range .Semantica}}<div class="msg-box semantica-box">{{.}}</div>{{end}}

				{{if .EsValido}}
					<!-- 4. ÁRBOL AST -->
					<div class="header-phase">4. Árbol de Sintaxis Abstracta (AST)</div>
					<div class="tree-area">
						<div class="tree">
							<ul>
								<li>
									<div class="node">= <span class="v-blue">{{.Area}}</span></div>
									<ul>
										<li><div class="node">area</div></li>
										<li>
											<div class="node"><span class="t-red">t2</span> / <span class="v-blue">{{.T2}}</span></div>
											<ul>
												<li>
													<div class="node"><span class="t-red">t1</span> * <span class="v-blue">{{.T1}}</span></div>
													<ul>
														<li><div class="node">base <span class="v-blue">{{.Base}}</span></div></li>
														<li><div class="node">altura <span class="v-blue">{{.Altura}}</span></div></li>
													</ul>
												</li>
												<li><div class="node">2</div></li>
											</ul>
										</li>
									</ul>
								</li>
							</ul>
						</div>
					</div>

					<!-- 5. C3D -->
					<div class="header-phase">5. Generación de Código Intermedio (C3D)</div>
					<div class="c3d-console">
						<div>t1 = {{.Base}} * {{.Altura}}</div>
						<div>t2 = t1 / 2</div>
						<div>area = t2</div>
					</div>
				{{end}}
			{{end}}
		</div>
	</body>
	</html>
	`

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var d FaseCompilador
		if r.Method == http.MethodPost {
			bStr := r.FormValue("base")
			hStr := r.FormValue("altura")
			d.Procesado = true

			// --- SIMULACIÓN DE ANALIZADORES ---

			// 1. LÉXICO: Identificamos componentes
			d.Tokens = []struct{ Lexema, Tipo, Valor string }{
				{"area", "IDENTIFICADOR", "Pendiente"},
				{"=", "ASIGNACIÓN", "-"},
				{bStr, "LITERAL/ID", bStr},
				{"*", "OPERADOR_MULT", "-"},
				{hStr, "LITERAL/ID", hStr},
				{"/", "OPERADOR_DIV", "-"},
				{"2", "CONSTANTE", "2"},
			}

			// 2. SINTÁCTICO: Validamos la estructura de la oración
			d.Sintaxis = []string{
				"✓ Estructura reconocida: <ID> '=' <EXPRESIÓN>",
				"✓ Jerarquía establecida: Multiplicación precede a división (Izquierda a derecha).",
				"✓ Árbol sintáctico construido correctamente en memoria.",
			}

			// 3. SEMÁNTICO: Validamos coherencia y tipos
			b, errB := strconv.ParseFloat(bStr, 64)
			h, errH := strconv.ParseFloat(hStr, 64)

			if errB != nil || errH != nil {
				d.Semantica = []string{"❌ ERROR SEMÁNTICO: Los operandos no son numéricos coherentes."}
			} else if b <= 0 || h <= 0 {
				d.Semantica = []string{"⚠️ ADVERTENCIA SEMÁNTICA: Los valores deben ser positivos para representar un área física."}
			} else {
				d.EsValido = true
				d.Base, d.Altura = b, h
				d.T1 = b * h
				d.T2 = d.T1 / 2
				d.Area = d.T2

				d.Semantica = []string{
					"✓ Coherencia de Tipos: Los datos son compatibles con operaciones aritméticas.",
					"✓ Análisis de Ámbito: Las variables 'base' y 'altura' están definidas.",
					"✓ Resultados calculados con éxito.",
				}

				// Actualizamos el valor final en los tokens después del semántico
				d.Tokens[0].Valor = fmt.Sprintf("%.2f", d.Area)
			}
		}
		tmpl := template.Must(template.New("fases").Parse(htmlTemplate))
		tmpl.Execute(w, d)
	})

	fmt.Println("Servidor iniciado en http://localhost:8002")
	http.ListenAndServe(":8002", nil)
}
