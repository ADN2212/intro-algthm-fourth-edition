package main

import (
	"fmt"
)

type node struct {
	name     string
	val      int //puede ser cualquier vaina pero para simplificar
	operator rune
	left     *node
	rigth    *node
}

func (n *node) asString() string {
	return fmt.Sprintf("Node(%v, %v, %v)", n.name, n.val, string(n.operator))
}

func main() {
	fmt.Println("Cambio asociatividad del operaciones al tranformar el AST")

	head := node{
		name:     "root",
		operator: '^',
	}
	node2 := node{
		name: "node2",
		val:  2,
	}
	node3 := node{
		name:     "node3",
		operator: '^',
	}
	head.left = &node2
	head.rigth = &node3
	node4 := node{
		name: "node4",
		val:  3,
	}
	node5 := node{
		name:     "node5",
		operator: '^',
	}
	node3.left = &node4
	node3.rigth = &node5
	node6 := node{
		name: "node6",
		val:  4,
	}
	node7 := node{
		name: "node7",
		val:  5,
	}
	node5.left = &node6
	node5.rigth = &node7

	head.lookTree()
	fmt.Println(head.isToTheLeft())
	head.flipAssociativityToLeft()
	fmt.Println(head.isToTheLeft())
	head.lookTree()
}

func (root *node) lookTree() {
	if root.left != nil {
		fmt.Printf("%v <- %v \n", root.left.asString(), root.asString())
		root.left.lookTree()
	}
	if root.rigth != nil {
		fmt.Printf("%v -> %v \n", root.asString(), root.rigth.asString())
		root.rigth.lookTree()
	}
}

// este algoritmo asume que el tree esta asociado a la derecha
// La idea aqui es la siguiente:
// supongamos que tenemos la operacion 2^3^4
// la cual es asociativa hacia la deracha, es decir, se calcula como 2^(3^4)
// el parser transforma esto en un Abstrac syntaxt Tree que hace que el interprete ejecute primero las operaciones de derecha a izquierda,
// si quisieramos invertir la asociatividad tendriamos que hacer que se parsee como (2^3)^4
// lo cual implicaria transformar el AST (que para el caso es un binary tree) de manera tal que se ejecuten las operaciones de izquierda a derecha.
// este algoritmo hace dicha transformacion.
// esto surgio de mi estudio del libro https://craftinginterpreters.com/
// I guess this is O(h) con h = altura del arbol, but not sure.
func (root *node) flipAssociativityToLeft() {
	if root.rigth == nil {
		return //si no hay nada a la derecha no hay nada que hacer
	}
	i := 1
	for root.rigth.rigth != nil {
		oldLeftNode := root.left
		//dejo el operador de root porque estoy asumiendo que todo el tree tiene el mismo operator.
		//en un caso de uso real este deberia ser validado.
		newLeftNode := node{name: fmt.Sprintf("IN-%v", i), operator: root.operator}
		newLeftNode.left = oldLeftNode
		newLeftNode.rigth = root.rigth.left
		root.left = &newLeftNode
		root.rigth = root.rigth.rigth
		i++
	}
}

// verifica que el grafo este asociado a la izquierda.
// en este caso asociado quiere decir que su rama izquierda sea la mas profunda y la derecha solo tenga un child
// lo que signigica que cuando el interpreter vaya a evaluar el AST, esas sea las primeras operaciones en ser calculadas.
// ver https://craftinginterpreters.com/parsing-expressions.html
// ver https://craftinginterpreters.com/evaluating-expressions.html
func (root *node) isToTheLeft() bool {
	//1-si el nodo no tiene hijos asumimos que esta bien
	if root.left == nil && root.rigth == nil {
		return true
	}
	//2-el nodo de la deracha no debe tener hijos
	if !(root.rigth.rigth == nil && root.rigth.left == nil) {
		return false
	}
	//3-el nodo de la izquierda debe estar definido
	//y repetimos recursivamente
	return true && root.left != nil && root.left.isToTheLeft()
}
