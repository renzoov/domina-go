# domina-go: temario

Aprobado el 2026-12-20. **3 líneas, 36 secciones y 317 lecciones.** Cada sección cierra con un Reto. Entre corchetes, la versión de Go que trajo la novedad. Las decisiones están en [`decisiones.md`](decisiones.md).

**Primera versión:** secciones 0, 1, 2, 3 y 18.

## Línea 1 · El lenguaje

### 0. De 2007 a hoy (7 lecciones)
1. Una compilación de 45 minutos: por qué nació
2. Tres autores: Griesemer, Pike y Thompson
3. Las ideas que heredó: C, Oberon y CSP
4. Go o Golang: el nombre y el *gopher*
5. Go 1 y la promesa de compatibilidad
6. Diez años de debate: la llegada de los genéricos
7. Dos versiones al año: cómo nace una novedad

*Gráfico:* Línea de tiempo con las versiones y lo que trajo cada una.

### 1. Antes de empezar (9 lecciones)
1. Qué es Go y dónde se usa
2. Instalar Go y elegir editor
3. Tu primer programa, palabra por palabra
4. `go run` y `go build`
5. `go mod init`: todo empieza en un módulo
6. `gofmt`: se acabó discutir el formato
7. Leer un error de compilación
8. Variables e importaciones sin usar: por qué no compila
9. ¿Ya programas? Lo que cambia viniendo de C#, Java o JavaScript

*Gráfico:* Del archivo `.go` a un solo ejecutable, para cada sistema.

### 2. Variables y tipos (10 lecciones)
1. `var` y `:=`
2. El valor cero: nada queda sin inicializar
3. Enteros: tamaños y desbordamiento
4. Decimales y dinero
5. Booleanos y operadores
6. Convertir entre tipos: siempre a mano
7. Constantes y constantes sin tipo
8. `iota` y las enumeraciones de Go
9. Ámbito y variables que se tapan
10. Tipos propios y alias

*Gráfico:* Cajas de distinto tamaño, cada una con su valor cero.

### 3. Control de flujo (7 lecciones)
1. `if` con declaración incluida
2. `for`: el único bucle
3. Repetir con `range`
4. Contar con `range 10` [1.22]
5. La variable del bucle: el error que Go corrigió [1.22]
6. `switch` sin `break`
7. `break`, `continue` y etiquetas

*Gráfico:* El camino que toma el programa, iluminado paso a paso.

### 4. Funciones (9 lecciones)
1. Parámetros y resultados
2. Devolver varios valores
3. Resultados con nombre
4. Cantidad variable de argumentos
5. Funciones como valores
6. Cierres: funciones que recuerdan
7. `defer`
8. Las trampas de `defer`
9. Todo se pasa por valor

*Gráfico:* La pila de `defer`: lo último que entra es lo primero que sale.

### 5. Arreglos y slices (9 lecciones)
1. Arreglos: tamaño fijo
2. Slices: una ventana
3. Longitud y capacidad
4. `append` y la mudanza
5. Dos slices, un mismo arreglo
6. Copiar y recortar sin sorpresas
7. Slice `nil` y slice vacío
8. El paquete `slices` [1.21]
9. Slices de slices

*Gráfico:* Un *slice* como ventana sobre un arreglo que se muda al crecer.

### 6. Mapas (7 lecciones)
1. Crear, leer y escribir
2. ¿Existe la clave? El segundo valor
3. Borrar y vaciar: `delete` y `clear` [1.21]
4. El orden cambia a propósito
5. Qué puede ser clave
6. Conjuntos con mapas
7. El paquete `maps` [1.21]

*Gráfico:* Las claves que se reparten en grupos.

### 7. Texto (8 lecciones)
1. Cadenas: bytes que no cambian
2. Runas y UTF-8
3. Recorrer un texto
4. El paquete `strings`
5. Unir textos: `strings.Builder`
6. Dar formato con `fmt`
7. Convertir con `strconv`
8. Expresiones regulares

*Gráfico:* Una palabra vista como bytes, runas y letras.

### 8. Punteros (7 lecciones)
1. Qué es un puntero
2. `&` y `*` sin miedo
3. `new` con valor inicial [1.26]
4. Punteros `nil`
5. Punteros como parámetros
6. ¿Puntero o valor?
7. Por qué no hay aritmética de punteros

*Gráfico:* Flechas entre variables, y qué cambia al seguirlas.

### 9. Structs y métodos (9 lecciones)
1. Definir y crear structs
2. Structs anónimos y comparación
3. Métodos
4. Receptor por valor o por puntero
5. Funciones constructoras
6. Composición con *embedding*
7. *Embedding* no es herencia
8. Etiquetas de campo
9. Opciones funcionales

*Gráfico:* Un *struct* dentro de otro, y sus métodos que suben.

### 10. Interfaces (10 lecciones)
1. Cumplir sin declararlo
2. Interfaces pequeñas: `Stringer`, `Reader` y `Writer`
3. Dentro de una interfaz: tipo y valor
4. La trampa del `nil` que no es `nil`
5. `any`: cuando no sabes nada
6. Aserciones de tipo
7. `switch` de tipos
8. Componer interfaces
9. Acepta interfaces, devuelve structs
10. Inyectar dependencias sin framework

*Gráfico:* Una caja con dos compartimentos: el tipo y el valor.

### 11. Errores (9 lecciones)
1. Los errores son valores
2. `if err != nil`: por qué es así
3. Crear errores
4. Envolver con `%w`
5. Errores conocidos y `errors.Is`
6. Tipos de error: `errors.As` y `errors.AsType` [1.26]
7. Unir varios errores: `errors.Join` [1.20]
8. `panic` y `recover`
9. Buenas y malas costumbres

*Gráfico:* Un error envuelto en capas que se abren una a una.

### 12. Genéricos e iteradores (9 lecciones)
1. Funciones genéricas [1.18]
2. Restricciones y `comparable`
3. Conjuntos de tipos y `~`
4. Tipos genéricos
5. Métodos genéricos [1.27]
6. Inferencia de tipos
7. Iterar sobre funciones [1.23]
8. Crear tus iteradores: `iter.Seq` e `iter.Pull` [1.23]
9. ¿Genérico, interfaz o copia?

*Gráfico:* Un molde que toma la forma de cada tipo.


## Línea 2 · Go en el día a día

### 13. Paquetes y módulos (10 lecciones)
1. Paquetes y nombres con mayúscula
2. Organizar un proyecto
3. `internal`: puertas cerradas
4. `init` y el orden de arranque
5. Dependencias: `go get` y `go mod tidy`
6. Cómo elige Go las versiones
7. `go.sum`, *proxy* y seguridad
8. Publicar tu módulo
9. La versión 2 y su ruta
10. Varios módulos a la vez: `go.work` [1.18]

*Gráfico:* El árbol de dependencias y qué versión gana.

### 14. Las herramientas de Go (10 lecciones)
1. `go vet`
2. `go fix`: moderniza tu código [1.26]
3. Documentar y leer con `go doc`
4. Análisis con Staticcheck y golangci-lint
5. `govulncheck`: dependencias vulnerables
6. Depurar con Delve
7. Generar código: `go generate`
8. Herramientas del proyecto: la directiva `tool` [1.24]
9. Incluir archivos con `embed` [1.16]
10. Compilar para otro sistema

*Gráfico:* El taller: cada herramienta revisa el mismo código.

### 15. Archivos y datos (12 lecciones)
1. `io.Reader` e `io.Writer`
2. Leer y escribir archivos
3. Archivos grandes con `bufio`
4. Recorrer carpetas
5. Encerrar el acceso con `os.Root` [1.24]
6. JSON: de struct a texto
7. JSON: leer, validar y casos raros
8. JSON v2: qué cambia [1.27]
9. CSV y compresión
10. Identificadores con `uuid` [1.27]
11. Excel con Excelize: formato, fórmulas y gráficos
12. Reportes en PDF con tablas y gráficos

*Gráfico:* Lectores y escritores que se enchufan como tuberías.

### 16. Tiempo y registros (6 lecciones)
1. Fechas y el formato `2006-01-02`
2. Duraciones
3. Zonas horarias
4. Temporizadores y *tickers*
5. Registros con `slog` [1.21]
6. Niveles, grupos y JSON

*Gráfico:* El mismo instante en tres ciudades.

### 17. Programas de terminal (7 lecciones)
1. Argumentos y `flag`
2. Entrada, salida y códigos de salida
3. Configuración y variables de entorno
4. Cobra y subcomandos
5. Ejecutar otros programas
6. Señales: cerrar con elegancia
7. Interfaces de terminal con Bubble Tea

*Gráfico:* Datos que pasan de un comando a otro.

### 18. Goroutines y canales (10 lecciones)
1. Concurrencia no es paralelismo
2. Tu primera goroutine
3. Esperar con `WaitGroup.Go` [1.25]
4. Canales: pasar datos
5. Canales con espacio
6. Cerrar un canal y recorrerlo
7. `select`
8. Tiempos límite
9. Canales `nil`: para qué sirven
10. Bloqueos mutuos

*Gráfico:* Carriles que corren y tubos que los conectan.

### 19. Memoria compartida (7 lecciones)
1. Carreras de datos
2. El detector: `-race`
3. `Mutex` y `RWMutex`
4. `sync.Once` y sus variantes
5. Atómicos
6. `sync.Pool` y `sync.Map`
7. ¿Canal o candado?

*Gráfico:* Dos goroutines que chocan en el mismo dato.

### 20. Patrones de concurrencia (9 lecciones)
1. `context`: cancelar en cascada
2. Plazos y valores en `context`
3. Grupo de trabajadores
4. Repartir y juntar
5. Tuberías
6. `errgroup`: errores en grupo
7. Limitar la velocidad
8. Goroutines que nunca terminan
9. Cazar fugas con su perfil [1.27]

*Gráfico:* Una cancelación que baja en cascada por el árbol.

### 21. Servicios web (14 lecciones)
1. Un servidor en diez líneas
2. `Handler`: la interfaz central
3. Rutas con método y comodines [1.22]
4. Recibir y responder JSON
5. Validar la entrada
6. Middleware
7. Errores de una API
8. Plantillas HTML seguras
9. Sesiones y autenticación
10. CORS y protección entre orígenes [1.25]
11. Tiempos límite y cierre ordenado
12. Consumir otras APIs
13. Eventos del servidor (SSE)
14. Sockets TCP, por debajo de HTTP

*Gráfico:* Una petición que atraviesa las capas hasta su función.

### 22. Frameworks web (6 lecciones)
1. Qué resuelve un framework y qué ya trae Go
2. La API con `net/http`
3. La misma API con chi
4. La misma API con Gin
5. Echo y Fiber: en qué se diferencian
6. Cuál elegir

*Gráfico:* La misma petición recorriendo tres versiones de la misma API.

### 23. Bases de datos (7 lecciones)
1. `database/sql` y los controladores
2. El grupo de conexiones
3. Consultar y recorrer
4. Parámetros e inyección SQL
5. Valores nulos
6. Transacciones
7. Migraciones

*Gráfico:* Conexiones que se prestan y se devuelven.

### 24. ORM y alternativas (7 lecciones)
1. Qué resuelve un ORM y qué esconde
2. `pgx`: PostgreSQL sin intermediarios
3. `sqlc`: escribes SQL y genera Go
4. GORM: modelos y operaciones básicas
5. GORM: relaciones y el problema N+1
6. Ent: el esquema escrito en Go
7. Cuál elegir

*Gráfico:* La misma consulta con cada herramienta, y el SQL que llega a la base de datos.

### 25. Pruebas con `testing` (12 lecciones)
1. Por qué probar, y qué probar
2. Tu primera prueba
3. Mensajes de fallo que ayudan
4. Tablas de casos
5. Subpruebas con `t.Run`
6. Ayudantes, limpieza y carpetas temporales
7. Pruebas en paralelo
8. Ejemplos que también son documentación
9. Comparar con `go-cmp`
10. ¿Hace falta Testify?
11. Cobertura: qué dice y qué no
12. Medir con `b.Loop` [1.24]

*Gráfico:* Una tabla de casos que se ejecuta fila por fila.

### 26. Probar software de verdad (12 lecciones)
1. Tipos de prueba
2. Dobles con interfaces pequeñas
3. Probar servicios con `httptest`
4. Probar contra una base de datos real
5. Tiempo y concurrencia: `testing/synctest` [1.25]
6. TDD: rojo, verde y refactorizar
7. *Fuzzing*: datos que no imaginaste [1.18]
8. Archivos de referencia
9. Probar programas de terminal
10. Código difícil de probar: cómo rediseñarlo
11. Pruebas de mutación
12. Integración continua

*Gráfico:* Cada pieza real se cambia por un doble.

### 27. Entrega y buenas costumbres (9 lecciones)
1. Un ejecutable con su versión dentro
2. Reducir el tamaño del ejecutable
3. Go en contenedores mínimos
4. Publicar con GoReleaser
5. Métricas y trazas con OpenTelemetry
6. Seguridad: entradas, secretos y cifrado
7. Código que parece Go
8. Errores clásicos de Go
9. Revisar código escrito con IA

*Gráfico:* De tu computadora a una imagen mínima en el servidor.

### 28. WebSockets (10 lecciones)
1. Preguntar cada rato, eventos del servidor o WebSockets
2. Cómo nace un WebSocket: el saludo por HTTP
3. Constrúyelo tú: un servidor mínimo con `net/http`
4. Con librería: `coder/websocket`
5. Una goroutine que lee y otra que escribe
6. Repartir mensajes: el patrón *hub*
7. Clientes lentos y conexiones muertas
8. Sesión, permisos y límites
9. Varias copias del servidor
10. Probarlo y cerrar con orden

*Gráfico:* Mensajes que van y vienen por una conexión abierta.

### 29. GraphQL (6 lecciones)
1. Qué es y cuándo conviene frente a REST
2. Del esquema al código: gqlgen
3. Escribir los *resolvers*
4. Crear y editar: mutaciones y errores
5. El problema N+1, y cómo agrupar lecturas
6. Sesión, permisos y consultas demasiado costosas, y sus pruebas

*Gráfico:* Una consulta en árbol que recoge justo los campos pedidos.

### 30. gRPC (10 lecciones)
1. Qué es y cuándo conviene
2. El contrato: un archivo `.proto`
3. Protocol Buffers: por qué los mensajes pesan menos
4. Generar el código y tu primer servidor
5. Un cliente, y `context` de punta a punta
6. Cuatro formas de llamar: una respuesta, o flujos de ida, vuelta y ambos
7. Errores, tiempos límite y cancelación
8. Interceptores, permisos y conexión segura
9. Cambiar el contrato sin romper a nadie, y probarlo
10. REST, WebSockets, GraphQL o gRPC: cuál elegir

*Gráfico:* El mismo contrato genera los dos extremos de la llamada.

### 31. Qué puedo construir (7 lecciones)
1. APIs y servicios web
2. Microservicios
3. La nube: Docker, Kubernetes y Terraform están hechos en Go
4. Herramientas de terminal
5. Go en el navegador: WebAssembly y TinyGo
6. Aparatos pequeños con TinyGo
7. Agentes e inteligencia artificial

*Gráfico:* Un mapa de caminos que salen de Go.


## Línea 3 · Por dentro

### 32. El planificador (7 lecciones)
1. Goroutine frente a hilo
2. G, M y P: las tres piezas
3. Robar trabajo
4. Qué pasa cuando una goroutine espera
5. Interrumpir a quien no suelta
6. `GOMAXPROCS` y los contenedores [1.25]
7. Un canal por dentro

*Gráfico:* Goroutines, hilos y procesadores que se roban trabajo.

### 33. Memoria y recolección (11 lecciones)
1. Pila y *heap*
2. Análisis de escape
3. La pila que crece
4. Cómo reparte memoria Go
5. Recolección concurrente en tres colores
6. Green Tea: el recolector actual [1.26]
7. `GOGC` y `GOMEMLIMIT` [1.19]
8. Alinear los campos de un struct
9. Mapas por dentro: tablas suizas [1.24]
10. Punteros débiles y limpieza [1.24]
11. El modelo de memoria

*Gráfico:* El recolector que marca y limpia mientras el programa corre.

### 34. Rendimiento (9 lecciones)
1. Medir antes de cambiar
2. Comparar con `benchstat`
3. Perfil de CPU con `pprof`
4. Perfil de memoria
5. Trazas de ejecución
6. La caja negra: *flight recorder* [1.25]
7. Menos asignaciones
8. Optimizar con perfiles: PGO [1.21]
9. Cachés del procesador y falsa compartición

*Gráfico:* Un gráfico de llamas que señala dónde se va el tiempo.

### 35. El compilador y las fronteras (9 lecciones)
1. Del código al ejecutable
2. Código en línea y otras optimizaciones
3. Leer el ensamblador que genera Go
4. Reflexión
5. `unsafe`: sin red
6. Llamar a C con cgo
7. Instrucciones vectoriales: `simd` [experimental]
8. Criptografía poscuántica [1.24 y 1.27]
9. Cómo seguir las novedades: propuestas y notas de versión

*Gráfico:* Tu código que se transforma hasta ser instrucciones de máquina.

