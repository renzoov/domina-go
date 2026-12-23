# domina-go: decisiones

Acordadas el 2026-12-22 en una sesión de preguntas y respuestas (grill-me, una pregunta a la vez). El temario está en [`temario.md`](temario.md). Desde ahora este documento es la referencia; `ideas/domina-go.md` queda como historia.

## Producto

- Web de la familia domina-*, en español, para aprender **Go** a fondo. Sin cuentas ni servidor.
- **Público:** desde cero, con atajos para quien ya programa, sobre todo si viene de C#, Java o JavaScript.
- **Lo que la distingue:** ver las goroutines y cómo se reparten el trabajo.
- **Base técnica: domina-csharp** (motor en el navegador, editor, ejemplos verificados, laboratorios, progreso). De domina-arquitectura se toman la generación del temario, el mapa del sitio y la página 404; de domina-algoritmos, la idea de un reproductor de pasos con pruebas. Las piezas se copian, sin librería compartida. El diseño es nuevo.

## Versión de Go

- **Go 1.27 en la v1**, solo con sus parches. Las novedades llevan una insignia con su versión.
- Go 1.28 se adopta después de la v1, cuando haya salido su primer parche: regenerar el motor, ejecutar de nuevo todos los ejemplos, actualizar Novedades y revisar las lecciones afectadas. Desde ahí, lo mismo dos veces al año.
- El pie no lleva versión ni licencia (pedido el 2026-12-22): solo el nombre, el párrafo y «Creado por».

## Primera versión

- Secciones **0, 1, 2, 3 y 18**: 43 lecciones y 5 retos. Lo demás aparece como «en camino» y se publica por secciones, en orden.
- La sección 18 usa funciones, que se explican en la 4. Hasta que esa salga, lleva un aviso al inicio: «para quien ya programa».
- ~~**Sin proyectos.**~~ El usuario los pidió el 2026-12-22, antes de publicar. Cada uno sale cuando estén publicadas las secciones que practica. El primero, el inventario de una tienda, tras la sección 11; después, el simulador de cajas de un supermercado. La página de Proyectos aparece con el primero.

## Motor en el navegador

- **El compilador y el enlazador oficiales de Go, en WebAssembly**, dentro de un Web Worker. Nada se ejecuta en un servidor.
- **Se descarga solo cuando hace falta:** al pulsar «Ejecutar» o abrir un ejercicio de código, con barra de progreso y el peso a la vista. Después queda guardado en el navegador. No hay precarga.
- JSON y pruebas se bajan aparte, si el código los usa. `net/http` queda para simuladores y `.zip`.
- **Las salidas de los ejemplos se verifican en el PC del autor**, así que las lecciones no dependen del motor.
- **Móvil:** todo disponible. «Ejecutar» avisa del peso. Si el motor no arranca o tarda demasiado, hay un mensaje claro, queda la salida verificada y el Laboratorio ofrece copiar el código. Ninguna lección queda sin poder terminarse. Lo mismo vale para navegadores antiguos y conexiones que se cortan.

### Prueba técnica (2026-12-22)

Go 1.27.3, Chrome sin ventana, Windows 10. Resultados:

| Medida | Resultado |
|---|---|
| Compilar, enlazar y ejecutar «Hola, Go» | 1,2 s la primera vez, 0,6 s la segunda |
| Lo mismo con el PC ocupado | cerca de 4 s |
| Goroutines, `context`, JSON y métodos genéricos | 1 s |
| Memoria del compilador y el enlazador | hasta 93 MB cada uno |
| Bucle infinito | se detiene al instante; recargar el motor, 0,7 s |
| `testing`, subpruebas y `testing/synctest` | funcionan |

| Pieza (gzip) | Peso |
|---|---|
| Compilador | 10,1 MB |
| Enlazador | 2,9 MB |
| Paquetes comunes | 5,9 MB |
| JSON, pruebas y `slog` | 2,7 MB más |
| `net/http` | unos 10 MB más |

Lo aprendido:

- Se compilan sin modificar: `GOOS=js GOARCH=wasm go build cmd/compile` y `cmd/link`. Quitar los demás procesadores casi no reduce el peso.
- Los paquetes salen de `go list -deps -export`. `wasm_exec.js` necesita un sistema de archivos en memoria.
- **Bloqueo mutuo:** si no quedan temporizadores y el programa no terminó, se envía el evento `{id: 0}` y Go imprime su mensaje real. Si el programa no enlaza `syscall/js`, sale un `panic` falso; se evita con una importación oculta de `os`.

## Goroutines

- **v1:** un reproductor de carriles (goroutines) y tubos (canales), con avanzar, retroceder y pausar. Usa programas elegidos y sus pasos se comprueban con pruebas. En pantallas angostas los carriles van en vertical.
- **Después:** Rayos Go con código libre, sobre el mismo dibujo, tras una prueba técnica que registre los eventos reales. La pestaña de pila, *heap* y punteros también va después.
- Los ejemplos de la sección 18 se editan y ejecutan; la animación no cambia con el código del alumno.

## Lecciones

Los bloques con (*) van siempre en las lecciones con código:

1. **La pregunta** (*): una o dos líneas con el problema.
2. **Míralo** (*): el gráfico interactivo o la animación, antes de la explicación.
3. **La idea** (*): párrafos cortos, con más gráficos donde ayuden.
4. **El código** (*): ejemplos editables, con salida verificada e insignia de versión.
5. **Si vienes de otro lenguaje:** la diferencia con C#, Java o JavaScript, plegada.
6. **Ojo con esto:** el error típico, con el mensaje real de Go.
7. **Por dentro:** un adelanto que enlaza a la línea 3.
8. **Practica** (*): tres o cuatro ejercicios, en el cuadro de la derecha.
9. **En resumen** (*): de tres a cinco ideas.

**Historia:** la pregunta, el gráfico, el relato corto con sus fuentes, los ejercicios y el resumen.

Pocas líneas, varios gráficos por lección, nada de pura letra.

## Código

- **En español, con las costumbres de Go:** nombres propios sin tildes ni ñ (`prestamo`, `BuscarLibro`). Queda en inglés lo que Go fija o nadie traduce: `err`, `ctx`, `ok`, `String()`, *slice*, *goroutine*, *heap*.
- Comentarios y textos impresos en español, con tildes.
- Los mensajes del compilador se muestran en inglés, como salen, con su explicación en español.
- La primera aparición de un término en el texto propio de la lección enlaza al glosario (`src/lib/enlaces-glosario.mjs`): nunca en títulos, código, componentes ni en la lección que lo explica, y como mucho cinco por lección.

## Ejercicios

1. **Predice la salida**
2. **Ordena el código**
3. **Detective:** hallar el fallo desde un error real del compilador o un `panic`.
4. **Laboratorio:** escribir código y comprobarlo con pruebas ocultas.
5. **Autoevaluación:** cuatro preguntas antes de cada Reto, con enlaces a lo que conviene repasar.
6. **¿Quién espera a quién?** (sección 18): decir qué goroutine sigue, cuál queda bloqueada o si hay bloqueo mutuo.

Tres o cuatro por lección, en un cuadro fijo a la derecha. El Reto de cada sección mezcla varios y cierra con un Laboratorio. La sección 0 usa solo preguntas y ordenar hechos. «Sé el planificador», «Caza la fuga», «Caza el error» y «Reloj falso» salen con sus secciones.

## Páginas de la v1

Portada, temario, glosario, buscador, Mi progreso (con exportar e importar), Novedades (Go 1.18 a 1.27) y 404. Más adelante: Errores del compilador, Rayos Go y Proyectos.

**Portada, en este orden:**

1. Entrada: nombre, frase, «Empezar» y una animación permanente de goroutines.
2. Quiénes lo crearon: Robert Griesemer, Rob Pike y Ken Thompson, con el mismo peso y sus nombres animados. Sin fotos ni *gopher*.
3. Pruébalo aquí: un programa corto con su salida visible y editable.
4. El camino: las tres líneas, con un acceso para quien empieza y otro para quien ya programa.
5. Qué se construye con Go: Docker, Kubernetes y Terraform, sin logos.

## Diseño

- **Estructura de la familia, en todas las páginas, también en la portada** (corregido por el usuario el 2026-12-22; no hay página de inicio aparte):
  - **Menú lateral siempre visible:** logo con lema, buscador, la línea y su avance, sus secciones plegables con contador y «Para el camino» (Novedades, Glosario, Mi progreso). En el móvil se pliega tras un botón.
  - **Arriba a la derecha:** el selector de las tres líneas, que cambia el menú.
  - **Portada:** título y botones a la izquierda y algo vivo a la derecha; debajo, las demás secciones y el pie.
- **Cuadro de ejercicios «¡A practicar!»** (pedido por el usuario el 2026-12-22, como en las demás webs): columna derecha de cada lección, fija al bajar, con pasos numerados que se desbloquean al acertar; la corriente salta de un paso al siguiente. Con menos de 1360 px de ancho pasa al final de la lección. Boceto: `docs/bocetos/comun/practica.js`.
  - Ocupa el 43 % del ancho de la lección, entre 420 y 760 px.
- **Selector de rutas:** una sola barra partida por rayos. El lenguaje es índigo, Go en el día a día amarillo y Por dentro rosa; la corriente corre bajo la ruta activa y, al cambiar, una descarga salta de una a otra. El menú toma el color de la ruta.
- **Color en los textos** (pedido por el usuario el 2026-12-22): los subtítulos no van en blanco. Cada bloque tiene su color, con una chispa debajo; las palabras clave van en amarillo y las listas llevan rayos de colores. Estilos en `docs/bocetos/comun/tormenta.css`.
- **Sección de autores** (pedido por el usuario el 2026-12-22): los tres nombres grandes y con una animación permanente, y el año **2009** como pieza principal, hecho con la materia del diseño elegido. Referencias: domina-csharp, domina-html y domina-git. Antes de publicar hay que verificar las fechas y los datos de cada autor.
- Ronda 1 (01 a 10) descartada: sin menú lateral, autores flojos y sin año. Está en `docs/bocetos/descartados/ronda-1/`. Ronda 2 (11 a 20): diez mundos de luz. **Elegido el 15, Tormenta** (2026-12-22): arcos eléctricos entre goroutines, casi negro `#05060f`, índigo `#7a8bff`, amarillo `#ffe14d` y rosa `#ff5fa8`. 
- **Logo: «go con chispa»** (opción 2 de `docs/bocetos/logos.html`): g índigo, o rosa y rayo amarillo dentro de la o. Archivos: `docs/bocetos/logo.svg` y `docs/bocetos/favicon.svg` (sobre fondo oscuro propio, para que se vea en pestañas claras). 
- **Pie:** franja 6, «Tres carriles», y firma 2, «La electricidad salta entre letras», más pequeña. «Creado por @renzoov» y GitHub van **debajo del párrafo**, no al otro lado. Al pasar el mouse por GitHub, una descarga salta desde la firma y rodea el botón; el fondo no se pinta, porque eso ya lo hace otra web. Boceto: `docs/bocetos/pie.html`.
- Por etapas, con 10 opciones por ronda: bocetos (portada y una lección real) → logo y favicon → pie con la firma @renzoov animada → imagen para redes → tipografía y paleta.
- **Solo modo oscuro.** Sin pasteles, sin textos en gris apagado y con fondos que no estorben la lectura.
- Nada parecido a las webs hermanas ni al logo de Go o el *gopher*. El celeste no es el color principal, para no parecer una web oficial.
- Bocetos en `docs/bocetos/`, con una página para compararlos.

## Publicación

- Repositorio `renzoov/domina-go` y Cloudflare Pages.
- MIT para el código, CC BY 4.0 para el contenido y el aviso de la licencia BSD de Go, porque la web distribuye su compilador. El aviso va junto al compilador y en el README, no en el pie.
- La compilación del sitio no ejecuta Go: comprueba que todo esté verificado y se detiene si algo cambió.
- El motor se genera en el PC del autor y sus archivos comprimidos van en el repositorio; se regenera solo cuando haga falta.
- Cada lección enlaza a un formulario para reportar errores.

## Orden de trabajo

- [x] Decisiones y temario.
- [x] Diseño aprobado el 2026-12-22 (Tormenta). La imagen para redes: opción 1, Onda (2026-12-22), en `public/og.png`; las 10 opciones, en `docs/bocetos/redes.html`, se dibujan con `herramientas/redes.mjs`.
- [x] Base de la web, con el motor definitivo (20 MB; JSON, pruebas y otros paquetes se bajan aparte, 4 MB más; `net/http`, plantillas y bases de datos, otros 13 MB). El botón «Ejecutar» dice cuánto falta por bajar en cada ejemplo.
- [x] Lección piloto **2.2 El valor cero**, aprobada.
- [x] Ruta 1 completa: secciones 0 a 12 con sus retos (el usuario la amplió el 2026-12-22; el plan era 0 a 3). Falta que la revise.
- [x] Lección piloto **18.4 Canales: pasar datos**, con el gráfico `Carriles` y el ejercicio «¿Quién espera a quién?».
- [x] Ruta 2 completa: secciones 13 a 31 con sus retos (2026-12-22). Falta que la revise.
- [x] Ruta 3 completa: secciones 32 a 35 con sus retos (2026-12-22). Falta que la revise. Las medidas de rendimiento son reales, de un equipo Windows de 4 núcleos; las de cgo y contenedores, de Docker.
- [x] Novedades (`src/data/novedades.ts`; el código de «Ahora» se ejecuta en `ejemplos/novedades/`), Glosario (`src/data/glosario.ts`) y Mi progreso (2026-12-22). Falta que las revise.
- [x] Página de Proyectos (2026-12-22): bento con los 18 de la lista (`src/data/proyectos.ts`), cada uno con su dibujo, y acceso «Proyectos» en la barra superior. Todos en construcción; el usuario adelantó los proyectos a la v1. Niveles y sección previa son propuesta. Sin filtros ni diseños propios: los proyectos usan el mismo diseño que el resto de la web (pedido el 2026-12-22). Es un espacio aparte: `<Base proyectos>` quita el menú de lecciones y las rutas, y deja el logo y «Volver a las lecciones», que lleva al inicio.
- [x] Proyecto 1, Contador de palabras (2026-12-22): solo usa lo de las secciones 0 a 7. Falta que lo revise.
- [x] Proyecto 2, Inventario de una tienda (2026-12-22), con el diseño de las lecciones. Falta que lo revise.
- [x] Proyecto 3, Calculadora de expresiones (2026-12-22): siete pasos. Falta que lo revise.
- [x] Proyecto 4, Caché con límite (2026-12-22): seis pasos. Falta que lo revise.
- [x] Proyecto 5, Cajas de un supermercado (2026-12-22): seis pasos, sin candados porque llegan en la sección 19. Falta que lo revise.
- [x] Proyecto 6, Tu propio lenguaje (2026-12-22): ocho pasos; en el último se escriben casos que descubren un intérprete estropeado. Falta que lo revise. Con él acaban los del navegador.
- [x] Proyecto 7, Tu propio grep (2026-12-22): cinco pasos. Falta que lo revise.
- [x] Proyecto 8, Tareas en la terminal (2026-12-22): cinco pasos. Falta que lo revise.
- [x] Proyecto 9, Verificador de enlaces (2026-12-22): cuatro pasos. Falta que lo revise.
- [x] Proyecto 10, Acortador de enlaces (2026-12-22): cuatro pasos, con SQLite. Falta que lo revise.
- [x] Proyecto 11, API de reservas (2026-12-22): cinco pasos, con SQLite. Falta que lo revise.
- [x] Proyecto 12, Chat en tiempo real (2026-12-22): cuatro pasos; la página del chat ya viene hecha. Falta que lo revise.
- [x] Proyecto 13, Balanceador de carga (2026-12-22): cuatro pasos. Falta que lo revise.
- [x] Proyecto 14, Mini Redis (2026-12-22): cinco pasos. Falta que lo revise.
- [x] Proyecto 15, Cazar una fuga (2026-12-22): cinco pasos: el programa ya funciona y hay que curarlo. Falta que lo revise.
- [x] Proyecto 16, De Go 1.17 a hoy (2026-12-22): cinco pasos. Falta que lo revise.
- [x] Proyecto 17, Catálogo de videojuegos (2026-12-22): cinco pasos, con el código de gqlgen ya generado. Falta que lo revise.
- [x] Proyecto 18, Pedidos y existencias (2026-12-22): cinco pasos, con el código de gRPC ya generado. Falta que lo revise.
- Un proyecto del navegador: código en `proyectos/<slug>/{inicio,solucion}` y `prueba.go`; guía en `src/content/proyectos/<slug>.mdx`; `slug` en `src/data/proyectos.ts`; y `npm run proyectos`, que comprueba que la solución pasa y que el inicio falla en cada paso.
- Un proyecto del PC lleva además `proyectos/<slug>/base`, con lo que no cambia: `go.mod`, `go.sum`, `main.go` y `pasos_test.go`, con un `TestPasoN` por paso y una frase en español por subprueba. En la guía, un paso sin `funciones` enseña el archivo entero. `sh herramientas/modulos.sh <slug>` completa `go.mod` y `go.sum`. `npm run proyectos` avanza además como quien aprende: cada paso debe pasar sin lo que se escribe después. El .zip sale solo al construir la web (`src/pages/descargas`), con un `LEEME.md` hecho desde la guía.
- [x] Revisión final y publicación en https://domina-go.pages.dev (2026-12-22).

Los commits se hacen solo cuando el usuario los pide.

## Por comprobar

- [x] El motor en Firefox 162 y WebKit 27 (2026-12-22). Falta en Edge, un iPhone, un Mac y un Android reales.
- [x] Límite por archivo de Cloudflare Pages: 25 MiB; el mayor (`paquetes-web.bin`) mide 12,8 MB.
- [x] Nombre `domina-go` en Cloudflare Pages.
- [x] Archivos sueltos de las lecciones (2026-12-22): `npm run sueltos` compila los trozos de Go con lo que les falta (`herramientas/sueltos-contexto.mjs`), ejecuta el SQL y analiza JSON y go.mod. Los 18 que piden otro programa se comprobaron con él y guardan su huella en `REVISADOS`. Los bloques de terminal no se comprueban.
- [x] `npm audit` sin avisos (2026-12-22): `overrides` en `package.json` pide a svgo, que usa Astro, las versiones corregidas de css-select y css-what. Quitarlo cuando svgo las traiga.
- [x] Datos históricos de la portada y la sección 0, contrastados con go.dev, el blog de Go y los textos de Rob Pike (2026-12-22).
- [x] Curso y motor en Go 1.27.5 (2026-12-22): `scoop update go`, `npm run motor`, `npm run ejemplos`, `npm run proyectos -- --todos` y borrar la carpeta anterior de `public/motor/`.
