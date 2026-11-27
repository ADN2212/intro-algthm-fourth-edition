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
	return fmt.Sprintf("Node(%v, %v, %v)", n.name, n.val, n.operator)
}

func main() {
	fmt.Println("Let's do")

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
	head.flipAssociativityToLeft()
	head.lookTree()

	//Queda pendiente escrivir algoritmos que verifiquen la asociatividad (derecha e izquierda)
	//Tambien el algoritmo para cambiar la asociatividad hacia la derecha.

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
func (root *node) flipAssociativityToLeft() {
	fmt.Println("Cambiando la asociatividad hacia la izquierda ...")
	i := 1
	for root.rigth.rigth != nil {
		oldLeftNode := root.left
		newLeftNode := node{name: "intermediate node", operator: oldLeftNode.operator}
		newLeftNode.left = oldLeftNode
		newLeftNode.rigth = root.rigth.left
		root.left = &newLeftNode
		root.rigth = root.rigth.rigth
		i++
	}
}
