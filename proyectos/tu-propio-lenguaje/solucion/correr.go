package main

import (
	"errors"
	"fmt"
)

// Programa es lo que cambia mientras se ejecuta: las variables y lo que se ha dicho.
type Programa struct {
	Variables Entorno
	Dicho     []string
}

// Sentencia es cualquier cosa que se puede ejecutar.
type Sentencia interface {
	Ejecutar(p *Programa) error
}

type Di struct{ Que Expresion }

type Asigna struct {
	Nombre string
	Valor  Expresion
	Nueva  bool // lleva «sea» delante
	Linea  int
}

type Si struct {
	Condicion      Expresion
	Entonces, Sino []Sentencia
}

type Mientras struct {
	Condicion Expresion
	Cuerpo    []Sentencia
}

func (d Di) Ejecutar(p *Programa) error {
	v, err := d.Que.Evaluar(p.Variables)
	if err != nil {
		return err
	}
	p.Dicho = append(p.Dicho, fmt.Sprint(v))
	return nil
}

func (a Asigna) Ejecutar(p *Programa) error {
	if _, existe := p.Variables[a.Nombre]; !existe && !a.Nueva {
		return fmt.Errorf("línea %d: no existe «%s». Créala con sea", a.Linea, a.Nombre)
	}
	v, err := a.Valor.Evaluar(p.Variables)
	if err != nil {
		return err
	}
	p.Variables[a.Nombre] = v
	return nil
}

// todas ejecuta una lista en orden y se para en el primer error.
func (p *Programa) todas(lista []Sentencia) error {
	for _, s := range lista {
		if err := s.Ejecutar(p); err != nil {
			return err
		}
	}
	return nil
}

// cumple evalúa una condición. Da un error si no es verdadera ni falsa.
func (p *Programa) cumple(condicion Expresion) (bool, error) {
	v, err := condicion.Evaluar(p.Variables)
	if err != nil {
		return false, err
	}
	b, ok := v.(bool)
	if !ok {
		return false, errors.New("la condición debe ser una comparación")
	}
	return b, nil
}

// Ejecutar elige uno de los dos caminos.
func (s Si) Ejecutar(p *Programa) error {
	ok, err := p.cumple(s.Condicion)
	if err != nil {
		return err
	}
	if ok {
		return p.todas(s.Entonces)
	}
	return p.todas(s.Sino)
}

// Ejecutar repite el cuerpo mientras se cumpla la condición.
func (m Mientras) Ejecutar(p *Programa) error {
	for {
		ok, err := p.cumple(m.Condicion)
		if err != nil || !ok {
			return err
		}
		if err := p.todas(m.Cuerpo); err != nil {
			return err
		}
	}
}

// Correr ejecuta un programa entero. Si falla, da también lo que ya se había dicho.
func Correr(codigo string) ([]string, error) {
	fichas, err := Partir(codigo)
	if err != nil {
		return nil, err
	}
	l := &lector{fichas: fichas}
	var lista []Sentencia
	for l.mira().Tipo != Fin {
		s, err := l.sentencia()
		if err != nil {
			return nil, err
		}
		lista = append(lista, s)
	}
	p := &Programa{Variables: Entorno{}}
	err = p.todas(lista)
	return p.Dicho, err
}
