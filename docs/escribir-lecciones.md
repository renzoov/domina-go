# Escribir lecciones

Cada sección tiene un guion en `docs/guiones/`. `node herramientas/partir.mjs docs/guiones/NN-x.txt <sección>` crea sus `.mdx` y sus programas; después, `npm run ejemplos` los ejecuta con Go y guarda las salidas.

- `@@@ <lección> | <minutos>` abre una lección. El nombre sale del título en `docs/temario.md` (`reto` para el reto).
- `P:` la pregunta. `R:` el resumen para buscadores.
- `A <lección>`: pregunta de autoevaluación (solo en retos, cuatro).
- `E <tipo> <id>`: ejercicio `opciones`, `predice`, `ordena`, `detective`, `espera` o `laboratorio`. Añade `falla` si el programa debe fallar.
- `?` enunciado, `*` opción correcta, `-` otra opción, `+` al acertar, `!` al fallar, `1.` hechos por ordenar, `= patrón => aviso` exigencia del laboratorio.
- El código va entre `~~~`. `//!` marca la línea del detective; `//[` y `//]`, las líneas por ordenar.
- En `espera`, `> nombre = sigue|espera|termina` da el estado de cada goroutine en el momento del enunciado.
- `---` y después el texto. `~~~ go nombre` es un ejemplo; `~~~ traza nombre`, uno paso a paso: marcas `//#a` en el código, `::` y pasos `#a | texto | x=1; y=2 | salida`.
- `~~~ carriles nombre | main, cocina`: goroutines en el tiempo, con los pasos `a,b | texto | corre; espera | 1>0 dato`. Una marca (o `-`) y un estado (`no`, `corre`, `espera`, `fin`) por goroutine; el dato va de la segunda a la primera.
- `~~~ archivo go.mod` muestra un archivo que no se ejecuta; `npm run sueltos` lo comprueba, y si le falta algo para compilar se añade en `herramientas/sueltos-contexto.mjs`; `~~~ consola`, órdenes (con `$ `) y lo que responden. Copia respuestas reales.
- `~~~ go nombre compila` solo se compila: es para lo que necesita un servicio de fuera. Un programa con `func TestX` y sin `main` se ejecuta como prueba.
- Las librerías van en `ejemplos/go.mod`. En el navegador solo corre la biblioteca estándar, así que un laboratorio no puede usar otra cosa.
- `<Arbol pasos={[{t:"…",n:"app; chi|v5<app*; log<app!"}]} />`: nodo, detalle tras `|`, padre tras `<`, y `*` encendido, `!` fallo, `~` apagado.
- `<Charla entre={["Cliente","Servidor"]} pasos={[{t:"…",m:"0>1 GET /"},{t:"…",m:"1: busca"}]} />`: mensajes entre participantes; termina en `!` si es un fallo.
- El código sin `package main` recibe el paquete, las importaciones y, si falta, `func main`.
- Gráficos: `Traza`, `Memoria`, `Tarjetas`, `Flujo`, `Compara`, `Linea`, `Camino`, `Juega`, `Carriles`, `Arbol` y `Charla` (en `src/components/grafico/`).
- Molde: Míralo, La idea, El código, ¿Vienes de otro lenguaje?, Ojo, Por dentro, En resumen. Poco texto y varios gráficos.
- Un ejemplo que usa librerías escribe su `import` completo. Sus versiones están en `ejemplos/go.mod`, y el código generado (Ent, sqlc, gqlgen, gRPC), en `ejemplos/_lib`, que se importa como `ejemplos/<carpeta>`. No se ejecuta en el navegador: la web ofrece «Copiar».
- Los laboratorios solo usan la biblioteca estándar. Las reglas `=` ignoran los comentarios.
- Un ejemplo cuyo nombre acaba en `-pc` no se ofrece en el navegador aunque use solo la biblioteca estándar (interrupciones, varios núcleos, tiempos).
- `<Planificador pasos={[{t:"…",n:"P0 M1: G1 | G2 G3; P1 M2: -; cola global: G7*"}]} />`: procesador, hilo, lo que ejecuta y su cola; una fila suelta es «nombre: fichas». `*` recién movida, `!` atascada.
- `<Llamas barras="main 100; leer 40<main" pasos={[{t:"…",on:["leer"]}]} />`: gráfico de llamas, con tantos por ciento del total.
- En `Arbol`, `+` marca un nodo terminado (negro, en el recolector).
