#!/bin/sh
# Completa go.mod y go.sum de un proyecto del PC a partir de su solución: sh herramientas/modulos.sh mini-redis
set -e; p="proyectos/$1"; t=$(mktemp -d); cp -r "$p/base/." "$p/solucion/." "$t"; (cd "$t" && go mod tidy); cp "$t/go.mod" "$p/base/"; [ -f "$t/go.sum" ] && cp "$t/go.sum" "$p/base/"; rm -rf "$t"
