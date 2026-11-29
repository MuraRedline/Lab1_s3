package list

import (
	"fmt"
	"strings"
)

type Node struct {
	number string
	next   *Node
}

type List struct {
	head *Node
}

func AddToHead(ptr *List, element string) {
	newNode := &Node{number: element, next: ptr.head}
	ptr.head = newNode
}

func AddToEnd(ptr *List, element string) {
	newNode := &Node{number: element, next: nil}
	if ptr.head == nil {
		ptr.head = newNode
	} else {
		nextNode := ptr.head
		for nextNode.next != nil {
			nextNode = nextNode.next
		}
		nextNode.next = newNode
	}
}

// Добавление перед первым найденным значением.
func AddBefore(ptr *List, target string, element string) {
	current := ptr.head
	var previous *Node
	for current != nil && current.number != target {
		previous = current
		current = current.next
	}
	if current == nil {
		fmt.Println("элемент не найден")
		return
	}
	newNode := &Node{number: element, next: current}
	if previous == nil {
		ptr.head = newNode
	} else {
		previous.next = newNode
	}
}

// Добавление после первого найденного значения.
func AddAfter(ptr *List, target string, element string) {
	current := ptr.head
	for current != nil && current.number != target {
		current = current.next
	}
	if current == nil {
		fmt.Println("элемент не найден")
		return
	}
	newNode := &Node{number: element, next: current.next}
	current.next = newNode
}

// Удаление узла перед первым найденным значением.
func DeleteBefore(ptr *List, target string) {
	if ptr.head == nil || ptr.head.number == target {
		fmt.Println("нет элемента для удаления перед значением")
		return
	}
	current := ptr.head
	var previous *Node
	for current.next != nil && current.next.number != target {
		previous = current
		current = current.next
	}
	if current.next == nil {
		fmt.Println("элемент не найден")
		return
	}
	if previous == nil {
		ptr.head = current.next
	} else {
		previous.next = current.next
	}
	current.next = nil
}

// Удаление узла после первого найденного значения.
func DeleteAfter(ptr *List, target string) {
	current := ptr.head
	for current != nil && current.number != target {
		current = current.next
	}
	if current == nil {
		fmt.Println("элемент не найден")
		return
	}
	if current.next == nil {
		fmt.Println("нет элемента для удаления после значения")
		return
	}
	deleteNode := current.next
	current.next = deleteNode.next
	deleteNode.next = nil
}

func DeleteToHead(node *List) {
	if node.head != nil {
		deleteNode := node.head
		node.head = deleteNode.next
		deleteNode.next = nil
	}
}

func DeleteToEnd(node *List) {
	if node.head != nil {
		if node.head.next == nil {
			node.head = nil
		} else {
			deleteNode := node.head
			for deleteNode.next.next != nil {
				deleteNode = deleteNode.next
			}
			deleteNode.next = nil
		}
	}
}

func DeleteValue(ptr *List, element string) {
	newNode := ptr.head
	var previous *Node
	for newNode != nil && newNode.number != element {
		previous = newNode
		newNode = newNode.next
	}
	if newNode == nil {
		fmt.Println("ошибка")
		return
	}
	if previous == nil {
		ptr.head = newNode.next
	} else {
		previous.next = newNode.next
	}
	newNode.next = nil
}

func Quest(ptr *List, element string) {
	newNode := ptr.head
	for newNode != nil {
		if newNode.number == element {
			fmt.Println("найдено")
			return
		}
		newNode = newNode.next
	}
	fmt.Println("ошибка")
}

func PrintNode(ptr *List) {
	newNode := ptr.head
	if newNode == nil {
		fmt.Println("ошибка лситт пустой")
		return
	}
	fmt.Println("Лист:")
	for newNode != nil {
		fmt.Println(newNode.number)
		newNode = newNode.next
	}
}

func WorkList(comand string, list *List) {
	parts := strings.Fields(comand)
	if len(parts) < 2 {
		return
	}
	switch parts[1] {
	case "LPUSHHEAD":
		if len(parts) < 3 {
			return
		}
		AddToHead(list, parts[2])
	case "LPUSHEND":
		if len(parts) < 3 {
			return
		}
		AddToEnd(list, parts[2])
	case "LBEFORE":
		if len(parts) < 4 {
			return
		}
		AddBefore(list, parts[2], parts[3])
	case "LAFTER":
		if len(parts) < 4 {
			return
		}
		AddAfter(list, parts[2], parts[3])
	case "LDELBEFORE":
		if len(parts) < 3 {
			return
		}
		DeleteBefore(list, parts[2])
	case "LDELAFTER":
		if len(parts) < 3 {
			return
		}
		DeleteAfter(list, parts[2])
	case "LPOPHEAD":
		DeleteToHead(list)
	case "LRETURN":
		if len(parts) < 3 {
			return
		}
		Quest(list, parts[2])
	case "LPOPEND":
		DeleteToEnd(list)
	case "LPOPV":
		if len(parts) < 3 {
			return
		}
		DeleteValue(list, parts[2])
	case "PRINT":
		PrintNode(list)
	}
}
