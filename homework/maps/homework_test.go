package main

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go

type OrderedMap struct {
	root *Node
	size int
}

type Node struct {
	key         int
	value       int
	left, right *Node
}

func NewOrderedMap() OrderedMap {
	return OrderedMap{}
}

func (m *OrderedMap) Insert(key, value int) {
	if m.root == nil {
		m.root = &Node{
			key:   key,
			value: value,
		}
		m.size++
		return
	}
	current := m.root
	for {
		if current.key < key {
			if current.right == nil {
				current.right = &Node{
					key:   key,
					value: value,
				}
				m.size++
				return
			}
			current = current.right
		} else {
			if current.left == nil {
				current.left = &Node{
					key:   key,
					value: value,
				}
				m.size++
				return
			}
			current = current.left
		}
	}
}

func (m *OrderedMap) Erase(key int) {
	if m.Contains(key) {
		m.size--
	}
	m.root = erase(m.root, key)
}

func erase(node *Node, key int) *Node {
	if node == nil {
		return nil
	}
	if key < node.key {
		node.left = erase(node.left, key)
		return node
	}
	if key > node.key {
		node.right = erase(node.right, key)
		return node
	}
	if node.left == nil {
		return node.right
	}
	if node.right == nil {
		return node.left
	}
	sl := node.right
	for sl.left != nil {
		sl = sl.left
	}
	node.key = sl.key
	node.value = sl.value
	node.right = erase(node.right, sl.key)
	return node
}

func (m *OrderedMap) Contains(key int) bool {
	if m.root == nil {
		return false
	}
	current := m.root
	for {
		if current.key == key {
			return true
		}
		if current.key < key {
			if current.right == nil {
				return false
			}
			current = current.right
			continue
		}
		if current.key > key {
			if current.left == nil {
				return false
			}
			current = current.left
			continue
		}
	}
}

func (m *OrderedMap) Size() int {
	return m.size
}

// такой вариант кажется более интуитивно понятным
func (m *OrderedMap) ForEach(action func(int, int)) {
	current := m.root
	stack := make([]*Node, 0)
	for current != nil || len(stack) > 0 {
		for current != nil {
			stack = append(stack, current)
			current = current.left
		}

		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		action(n.key, n.value)
		current = n.right
	}
}

// вариант с рекурсией, не очень нравится.
// func (m *OrderedMap) ForEach(action func(int, int)) {
// 	if m.root == nil {
// 		return
// 	}
// 	forEachNode(m.root, action)
// }

// func forEachNode(node *Node, action func(int, int)) {
// 	if node == nil {
// 		return
// 	}
// 	forEachNode(node.left, action)
// 	action(node.key, node.value)
// 	forEachNode(node.right, action)
// }

func TestCircularQueue(t *testing.T) {
	data := NewOrderedMap()
	assert.Zero(t, data.Size())

	data.Insert(10, 10)
	data.Insert(5, 5)
	data.Insert(15, 15)
	data.Insert(2, 2)
	data.Insert(4, 4)
	data.Insert(12, 12)
	data.Insert(14, 14)

	assert.Equal(t, 7, data.Size())
	assert.True(t, data.Contains(4))
	assert.True(t, data.Contains(12))
	assert.False(t, data.Contains(3))
	assert.False(t, data.Contains(13))

	var keys []int
	expectedKeys := []int{2, 4, 5, 10, 12, 14, 15}
	data.ForEach(func(key, _ int) {
		keys = append(keys, key)
	})

	assert.True(t, reflect.DeepEqual(expectedKeys, keys))

	data.Erase(15)
	data.Erase(14)
	data.Erase(2)

	assert.Equal(t, 4, data.Size())
	assert.True(t, data.Contains(4))
	assert.True(t, data.Contains(12))
	assert.False(t, data.Contains(2))
	assert.False(t, data.Contains(14))

	keys = nil
	expectedKeys = []int{4, 5, 10, 12}
	data.ForEach(func(key, _ int) {
		keys = append(keys, key)
	})

	assert.True(t, reflect.DeepEqual(expectedKeys, keys))
}
