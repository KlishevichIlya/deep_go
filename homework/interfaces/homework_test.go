package main

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go

type UserService struct {
	// not need to implement
	NotEmptyStruct bool
}
type MessageService struct {
	// not need to implement
	NotEmptyStruct bool
}

type Container struct {
	services map[string]func() interface{}
}

func NewContainer() *Container {
	return &Container{
		services: make(map[string]func() interface{}),
	}
}

func (c *Container) RegisterType(name string, constructor interface{}) {
	ctr, ok := constructor.(func() interface{})
	if !ok {
		panic("constructor must be a function that returns an interface{}")
	}
	c.services[name] = ctr
}

func (c *Container) Resolve(name string) (interface{}, error) {
	d, ok := c.services[name]
	if !ok {
		return nil, errors.New("Type was not registered: " + name)
	}
	return d(), nil
}

// Реализовал eager логику. Для Lazy нужно менять Resolve и работать через sync.Once видимо.
// Показалось, что такая реализация чище для домашки.
func (c *Container) RegisterSingletonType(name string, constructor interface{}) {
	ctr, ok := constructor.(func() interface{})
	if !ok {
		panic("constructor must be a function that returns an interface{}")
	}
	s := ctr()
	c.services[name] = func() interface{} {
		return s
	}
}

func TestDIContainer(t *testing.T) {
	container := NewContainer()
	container.RegisterType("UserService", func() interface{} {
		return &UserService{}
	})
	container.RegisterType("MessageService", func() interface{} {
		return &MessageService{}
	})

	userService1, err := container.Resolve("UserService")
	assert.NoError(t, err)
	userService2, err := container.Resolve("UserService")
	assert.NoError(t, err)

	u1 := userService1.(*UserService)
	u2 := userService2.(*UserService)
	assert.False(t, u1 == u2)

	messageService, err := container.Resolve("MessageService")
	assert.NoError(t, err)
	assert.NotNil(t, messageService)

	paymentService, err := container.Resolve("PaymentService")
	assert.Error(t, err)
	assert.Nil(t, paymentService)
}
