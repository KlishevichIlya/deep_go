package main

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go

type MultiError struct {
	errs []error
}

func (e *MultiError) Error() string {
	n := len(e.errs)
	return fmt.Sprintf("%d errors occured:\n\t* %s\n", n, strings.Join(func() []string {
		messages := make([]string, n)
		for i, err := range e.errs {
			messages[i] = err.Error()
		}
		return messages
	}(), "\t* "))
}

func (e *MultiError) Is(target error) bool {
	for _, err := range e.errs {
		if matchIs(err, target) {
			return true
		}
	}
	return false
}

func matchIs(err, target error) bool {
	if target == nil {
		return err == target
	}
	isComp := reflect.TypeOf(target).Comparable()
	if isComp && err == target {
		return true
	}
	if x, ok := err.(interface{ Is(error) bool }); ok && x.Is(target) {
		return true
	}
	switch x := err.(type) {
	case interface{ Unwrap() error }:
		return matchIs(x.Unwrap(), target)
	case interface{ Unwrap() []error }:
		for _, err := range x.Unwrap() {
			if err == nil {
				continue
			}
			if matchIs(err, target) {
				return true
			}
		}
	}
	return false
}

func (e *MultiError) Unwrap() []error {
	return e.errs
}

func (e *MultiError) As(target any) bool {
	if target == nil {
		panic("target cannot be nil")
	}
	val := reflect.ValueOf(target)
	t := val.Type()
	for _, err := range e.errs {
		if matchAs(err, target, val, t.Elem()) {
			return true
		}
	}
	return false
}

func matchAs(err error, target any, targetVal reflect.Value, targetType reflect.Type) bool {
	if err == nil {
		return false
	}
	if reflect.TypeOf(err).AssignableTo(targetType) {
		targetVal.Elem().Set(reflect.ValueOf(err))
		return true
	}
	if x, ok := err.(interface{ As(any) bool }); ok && x.As(target) {
		return true
	}
	switch x := err.(type) {
	case interface{ Unwrap() error }:
		return matchAs(x.Unwrap(), target, targetVal, targetType)
	case interface{ Unwrap() []error }:
		for _, err := range x.Unwrap() {
			if err == nil {
				continue
			}
			if matchAs(err, target, targetVal, targetType) {
				return true
			}
		}
	}
	return false

}

func Append(err error, errs ...error) *MultiError {
	if err == nil {
		err = &MultiError{}
	}
	multiErr, ok := err.(*MultiError)
	if !ok {
		multiErr = &MultiError{
			errs: []error{err},
		}
	}
	multiErr.errs = append(multiErr.errs, errs...)
	return multiErr
}

func TestMultiError(t *testing.T) {
	var err error
	err = Append(err, errors.New("error 1"))
	err = Append(err, errors.New("error 2"))

	expectedMessage := "2 errors occured:\n\t* error 1\t* error 2\n"
	assert.EqualError(t, err, expectedMessage)
}
