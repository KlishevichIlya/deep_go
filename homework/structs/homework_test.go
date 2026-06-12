package main

import (
	"math"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
)

type Option func(*GamePerson)

func WithName(name string) func(*GamePerson) {
	return func(person *GamePerson) {
		copy(person.name[:], name)
	}
}

func WithCoordinates(x, y, z int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.x = int32(x)
		person.y = int32(y)
		person.z = int32(z)
	}
}

func WithGold(gold int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.gold = int32(gold)
	}
}

func WithMana(mana int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.setBits(manaOffset, 10, mana)
	}
}

func WithHealth(health int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.setBits(healthOffset, 10, health)
	}
}

func WithRespect(respect int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.setBits(respectOffset, 4, respect)
	}
}

func WithStrength(strength int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.setBits(strengthOffset, 4, strength)
	}
}

func WithExperience(experience int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.setBits(experienceOffset, 4, experience)
	}
}

func WithLevel(level int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.setBits(levelOffset, 4, level)
	}
}

func WithHouse() func(*GamePerson) {
	return func(person *GamePerson) {
		person.setBits(houseOffset, 1, 1)
	}
}

func WithGun() func(*GamePerson) {
	return func(person *GamePerson) {
		person.setBits(gunOffset, 1, 1)
	}
}

func WithFamily() func(*GamePerson) {
	return func(person *GamePerson) {
		person.setBits(familyOffset, 1, 1)
	}
}

func WithType(personType int) func(*GamePerson) {
	return func(person *GamePerson) {
		person.setBits(typeOffset, 2, personType)
	}
}

const (
	BuilderGamePersonType = iota
	BlacksmithGamePersonType
	WarriorGamePersonType
)

type GamePerson struct {
	x, y, z, gold int32
	name          [42]byte
	extra         [6]byte
}

const (
	manaOffset       = 0
	healthOffset     = 10
	respectOffset    = 20
	strengthOffset   = 24
	experienceOffset = 28
	levelOffset      = 32
	typeOffset       = 36
	houseOffset      = 38
	gunOffset        = 39
	familyOffset     = 40
)

func (p *GamePerson) getBits(offset, count int) int {
	var result int
	for i := 0; i < count; i++ {
		bit := offset + i
		byteIndex := bit / 8
		bitIndex := bit % 8
		if p.extra[byteIndex]&(1<<bitIndex) != 0 {
			result |= (1 << i)
		}
	}
	return result
}

func (p *GamePerson) setBits(offset, count, value int) {
	for i := 0; i < count; i++ {
		bit := offset + i
		byteIndex := bit / 8
		bitIndex := bit % 8
		if value&(1<<i) != 0 {
			p.extra[byteIndex] |= 1 << bitIndex
		} else {
			p.extra[byteIndex] &^= 1 << bitIndex
		}

	}
}

func NewGamePerson(options ...Option) GamePerson {
	gp := GamePerson{}
	for _, opt := range options {
		opt(&gp)
	}
	return gp
}

func (p *GamePerson) Name() string {
	end := 0
	for end < len(p.name) && p.name[end] != 0 {
		end++
	}
	return string(p.name[:end])
}

func (p *GamePerson) X() int {
	return int(p.x)
}

func (p *GamePerson) Y() int {
	return int(p.y)
}

func (p *GamePerson) Z() int {
	return int(p.z)
}

func (p *GamePerson) Gold() int {
	return int(p.gold)
}

func (p *GamePerson) Mana() int {
	return p.getBits(manaOffset, 10)
}

func (p *GamePerson) Health() int {
	return p.getBits(healthOffset, 10)
}

func (p *GamePerson) Respect() int {
	return p.getBits(respectOffset, 4)
}

func (p *GamePerson) Strength() int {
	return p.getBits(strengthOffset, 4)
}

func (p *GamePerson) Experience() int {
	return p.getBits(experienceOffset, 4)
}

func (p *GamePerson) Level() int {
	return p.getBits(levelOffset, 4)
}

func (p *GamePerson) HasHouse() bool {
	return p.getBits(houseOffset, 1) != 0
}

func (p *GamePerson) HasGun() bool {
	return p.getBits(gunOffset, 1) != 0
}

func (p *GamePerson) HasFamilty() bool {
	return p.getBits(familyOffset, 1) != 0
}

func (p *GamePerson) Type() int {
	return p.getBits(typeOffset, 2)
}

func TestGamePerson(t *testing.T) {
	assert.LessOrEqual(t, unsafe.Sizeof(GamePerson{}), uintptr(64))

	const x, y, z = math.MinInt32, math.MaxInt32, 0
	const name = "aaaaaaaaaaaaa_bbbbbbbbbbbbb_cccccccccccccc"
	const personType = BuilderGamePersonType
	const gold = math.MaxInt32
	const mana = 1000
	const health = 1000
	const respect = 10
	const strength = 10
	const experience = 10
	const level = 10

	options := []Option{
		WithName(name),
		WithCoordinates(x, y, z),
		WithGold(gold),
		WithMana(mana),
		WithHealth(health),
		WithRespect(respect),
		WithStrength(strength),
		WithExperience(experience),
		WithLevel(level),
		WithHouse(),
		WithFamily(),
		WithType(personType),
	}

	person := NewGamePerson(options...)
	assert.Equal(t, name, person.Name())
	assert.Equal(t, x, person.X())
	assert.Equal(t, y, person.Y())
	assert.Equal(t, z, person.Z())
	assert.Equal(t, gold, person.Gold())
	assert.Equal(t, mana, person.Mana())
	assert.Equal(t, health, person.Health())
	assert.Equal(t, respect, person.Respect())
	assert.Equal(t, strength, person.Strength())
	assert.Equal(t, experience, person.Experience())
	assert.Equal(t, level, person.Level())
	assert.True(t, person.HasHouse())
	assert.True(t, person.HasFamilty())
	assert.False(t, person.HasGun())
	assert.Equal(t, personType, person.Type())
}
