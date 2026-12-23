# domina.go

**Aprende Go viendo cómo se mueve.** Un curso gratis, en español y sin cuentas, de tu primer programa al planificador de goroutines. El compilador oficial de Go corre en tu navegador: cambias un ejemplo, lo ejecutas y ves qué pasa, sin instalar nada.

**Sitio:** https://domina-go.pages.dev

![Portada de domina.go: el título «Siente la corriente de Go», el temario a la izquierda y goroutines que se pasan datos con arcos eléctricos](docs/imagenes/portada.webp)

## Contenido

- [Qué tiene el curso](#qué-tiene-el-curso)
- [Cómo es una lección](#cómo-es-una-lección)
- [Go que corre en tu navegador](#go-que-corre-en-tu-navegador)
- [El temario](#el-temario)
- [Proyectos](#proyectos)
- [Páginas de apoyo](#páginas-de-apoyo)
- [Cómo está hecho](#cómo-está-hecho)
- [Trabajar en el proyecto](#trabajar-en-el-proyecto)
- [Reportar un error](#reportar-un-error)
- [Licencia](#licencia)

## Qué tiene el curso

| | |
|---|---|
| **3 rutas** | El lenguaje, Go en el día a día y Por dentro |
| **36 secciones** | Cada una termina con un reto y una autoevaluación |
| **317 lecciones** | Cortas, con una animación o un gráfico para ver la idea antes de leerla |
| **1172 ejercicios** | 536 de elegir, 246 laboratorios de código, 222 de predecir la salida, 94 de encontrar el error, 65 de ordenar y 9 de goroutines que se esperan |
| **1285 ejemplos** | Pasados por Go: la salida que ves en la lección es la real |
| **18 proyectos** | 6 se hacen en el navegador y 12 se descargan con sus pruebas |
| **134 términos** | En un glosario enlazado desde las lecciones |

El curso está al día con **Go 1.27**. Lo que llegó en versiones recientes lleva una insignia con su versión.

## Cómo es una lección

Primero lo ves y después lo lees. Cada lección abre con una pregunta y una pieza que se mueve; luego vienen la idea, un ejemplo que puedes cambiar y un resumen. A la derecha, siempre a mano, el cuadro **«¡A practicar!»** con tres o cuatro ejercicios que se corrigen solos.

![La lección «El valor cero»: un rayo pone a cero los bytes de una variable y, a la derecha, el cuadro de ejercicios](docs/imagenes/leccion.webp)

## Go que corre en tu navegador

El botón **«Ejecutar»** compila y corre el programa con el compilador y el enlazador oficiales de Go, compilados a WebAssembly. **«Editar»** abre un editor para cambiarlo. Todo pasa en tu equipo: no hay servidor.

La primera vez se descargan unos 20 MB, y solo si ejecutas algo. Los paquetes menos comunes, como `net/http`, se descargan cuando un programa los usa.

![Un ejemplo abierto en el editor, con la salida del curso y, debajo, la tuya](docs/imagenes/editor.webp)

## El temario

**Ruta 1 · El lenguaje** (110 lecciones)

| # | Sección | Lecciones | # | Sección | Lecciones |
|---|---|---|---|---|---|
| 0 | De 2007 a hoy | 7 | 7 | Texto | 8 |
| 1 | Antes de empezar | 9 | 8 | Punteros | 7 |
| 2 | Variables y tipos | 10 | 9 | Structs y métodos | 9 |
| 3 | Control de flujo | 7 | 10 | Interfaces | 10 |
| 4 | Funciones | 9 | 11 | Errores | 9 |
| 5 | Arreglos y slices | 9 | 12 | Genéricos e iteradores | 9 |
| 6 | Mapas | 7 |  |  |  |

**Ruta 2 · Go en el día a día** (171 lecciones)

| # | Sección | Lecciones | # | Sección | Lecciones |
|---|---|---|---|---|---|
| 13 | Paquetes y módulos | 10 | 23 | Bases de datos | 7 |
| 14 | Las herramientas de Go | 10 | 24 | ORM y alternativas | 7 |
| 15 | Archivos y datos | 12 | 25 | Pruebas con `testing` | 12 |
| 16 | Tiempo y registros | 6 | 26 | Probar software de verdad | 12 |
| 17 | Programas de terminal | 7 | 27 | Entrega y buenas costumbres | 9 |
| 18 | Goroutines y canales | 10 | 28 | WebSockets | 10 |
| 19 | Memoria compartida | 7 | 29 | GraphQL | 6 |
| 20 | Patrones de concurrencia | 9 | 30 | gRPC | 10 |
| 21 | Servicios web | 14 | 31 | Qué puedo construir | 7 |
| 22 | Frameworks web | 6 |  |  |  |

**Ruta 3 · Por dentro** (36 lecciones)

| # | Sección | Lecciones | # | Sección | Lecciones |
|---|---|---|---|---|---|
| 32 | El planificador | 7 | 34 | Rendimiento | 9 |
| 33 | Memoria y recolección | 11 | 35 | El compilador y las fronteras | 9 |

El temario completo, lección a lección, está en [`docs/temario.md`](docs/temario.md).

## Proyectos

![La página de proyectos: un mosaico de tarjetas numeradas, cada una con su dibujo](docs/imagenes/proyectos.webp)

| # | Proyecto | Qué hace | Nivel | Dónde |
|---|---|---|---|---|
| 1 | Contador de palabras | ¿Qué palabra se repite más en un texto? | Fácil | Navegador |
| 2 | Inventario de una tienda | Entra mercancía, sale mercancía, y nunca vendes lo que no tienes. | Fácil | Navegador |
| 3 | Calculadora de expresiones | Entiende 2 + 3 × 4 y respeta el orden. | Intermedio | Navegador |
| 4 | Caché con límite | Recuerda lo último que usaste y olvida lo más viejo. | Intermedio | Navegador |
| 5 | Cajas de un supermercado | Abre y cierra cajas, y mira cómo crecen las colas. | Intermedio | Navegador |
| 6 | Tu propio lenguaje | Un intérprete pequeño: lee código que inventas tú y lo ejecuta. | Avanzado | Navegador |
| 7 | Tu propio grep | Busca un texto en miles de archivos a la vez. | Intermedio | Tu PC |
| 8 | Tareas en la terminal | Apunta, marca y borra sin tocar el ratón. | Fácil | Tu PC |
| 9 | Verificador de enlaces | Recorre una web y te dice qué enlaces están rotos. | Intermedio | Tu PC |
| 10 | Acortador de enlaces | De una dirección larguísima a una de seis letras. | Intermedio | Tu PC |
| 11 | API de reservas | Dos personas piden la misma mesa en el mismo instante. Solo una la consigue. | Avanzado | Tu PC |
| 12 | Chat en tiempo real | Salas, avisos y mensajes que llegan al momento. | Avanzado | Tu PC |
| 13 | Balanceador de carga | Reparte las visitas entre varios servidores. Si uno cae, nadie lo nota. | Avanzado | Tu PC |
| 14 | Mini Redis | Una base de datos en memoria que responde a un cliente de Redis de verdad. | Avanzado | Tu PC |
| 15 | Cazar una fuga | La memoria no para de subir. Encuentra al culpable. | Avanzado | Tu PC |
| 16 | De Go 1.17 a hoy | Moderniza un programa viejo sin romperlo. | Intermedio | Tu PC |
| 17 | Catálogo de videojuegos | Una API en GraphQL: cada cliente pide solo los datos que quiere. | Avanzado | Tu PC |
| 18 | Pedidos y existencias | Dos servicios que se hablan por gRPC y aguantan cuando el otro tarda. | Avanzado | Tu PC |

Los del **navegador** se construyen paso a paso en un editor con varios archivos: cada paso tiene sus comprobaciones, una pista y una solución.

![El proyecto «Contador de palabras»: la demostración a la izquierda y el editor con los pasos a la derecha](docs/imagenes/taller.webp)

Los del **PC** se descargan en un `.zip` con el código de partida y sus pruebas. Abres la carpeta en tu editor y `go test -run Paso1 ./...` te dice si el paso está bien.

## Páginas de apoyo

- **[Novedades](https://domina-go.pages.dev/novedades):** qué trajo cada versión, de la 1.18 a la 1.27, con el código de antes y el de ahora. Elige la tuya y verás qué ganas al actualizar.
- **[Glosario](https://domina-go.pages.dev/glosario):** cada término con su nombre en inglés, su lección y un juego para repasar.
- **[Mi progreso](https://domina-go.pages.dev/progreso):** lo que llevas en cada sección. Se guarda solo en tu navegador, y puedes llevártelo a otro con una copia.

![Novedades: Go 1.27 con el código de antes y el de ahora](docs/imagenes/novedades.webp)

## Cómo está hecho

- [Astro](https://astro.build) 7 con MDX. Genera páginas estáticas.
- El compilador, el enlazador y la biblioteca estándar de [Go](https://go.dev) en WebAssembly, en `public/motor/`.
- [CodeMirror](https://codemirror.net) 6 para el editor.
- Las animaciones, en canvas, SVG y TypeScript, sin librerías.
- Las fuentes Chakra Petch, Public Sans y Roboto Mono.

La construcción **no necesita Go**: las salidas de los ejemplos y el resultado de las pruebas ya están guardados. Si cambias un ejemplo o un proyecto y no lo vuelves a pasar por Go, la construcción falla.

## Trabajar en el proyecto

Necesitas Node.js 22.23.4 o más nuevo. Para cambiar ejemplos o proyectos, también Go 1.27.

```bash
npm install
npm run dev         # servidor de desarrollo
npm run build       # comprueba ejemplos, proyectos, archivos sueltos y tipos, y genera la web en dist/
npm run preview     # sirve dist/ para revisarla
npm run ejemplos    # ejecuta con Go los ejemplos nuevos o cambiados y guarda su salida
npm run proyectos   # la solución de cada proyecto pasa sus pruebas y el punto de partida no
npm run sueltos     # comprueba los archivos sueltos de las lecciones: trozos de Go, SQL, go.mod…
npm run motor       # regenera el compilador al cambiar de versión de Go
```

`npm run ejemplos -- --todos errores mapas` repite esas secciones enteras; `npm run ejemplos -- --todos`, las 36, y tarda varios minutos.

```text
src/content/lecciones/   una lección por archivo .mdx, en la carpeta de su sección
src/content/proyectos/   la guía de cada proyecto
src/components/          lección, gráficos, animaciones y proyectos
src/data/                proyectos, glosario, novedades y salidas de los ejemplos
src/scripts/             motor de Go, editor, ejercicios y progreso
ejemplos/                el código Go que muestran las lecciones
proyectos/<slug>/        código de partida, solución y pruebas de cada proyecto
herramientas/            comprueban y generan ejemplos, proyectos y el compilador
docs/                    temario, decisiones y cómo se escribe una lección
```

Para agregar una lección, añádela a [`docs/temario.md`](docs/temario.md), que es de donde sale el menú, y crea su `.mdx` con el nombre que da su título. Los detalles están en [`docs/escribir-lecciones.md`](docs/escribir-lecciones.md), y las decisiones del curso, en [`docs/decisiones.md`](docs/decisiones.md).

La web se publica en **Cloudflare Pages** desde la rama `main`: orden de compilación `npm run build`, carpeta de salida `dist` y la versión de Node de [`.node-version`](.node-version).

## Reportar un error

Al final de cada lección hay un enlace que abre el formulario con la página ya puesta. También puedes [abrir un _issue_](https://github.com/renzoov/domina-go/issues/new/choose) por un error en una lección, un problema del sitio o una sugerencia.

## Licencia

- **El código**, bajo licencia [MIT](LICENSE).
- **El contenido educativo**, bajo [CC BY 4.0](LICENSE-CONTENIDO.md): puedes copiarlo y adaptarlo si das crédito a domina.go.
- **`public/motor/`** incluye el compilador y la biblioteca estándar de Go, con su licencia BSD en `LICENSE.txt`.
