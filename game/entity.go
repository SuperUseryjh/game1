package game

import (
	"math/rand"
	"syscall/js"
)

type EntityType int

const (
	EntityPlayer EntityType = iota
	EntityCreature
	EntityParticle
)

type CreatureType int

const (
	CreatureCrab CreatureType = iota
	CreatureShell
	CreatureStarfish
	CreatureJellyfish
	CreatureOctopus
	CreatureCount
)

type Rarity int

const (
	Common Rarity = iota
	Uncommon
	Rare
	Epic
	Legendary
)

type Entity struct {
	ID        int
	Type      EntityType
	X         float64
	Y         float64
	Width     float64
	Height    float64
	VX        float64
	VY        float64
	Color     string
	Active    bool
	Creature  CreatureType
	Rarity    Rarity
	SpawnTime float64
	Value     int
}

type Player struct {
	X       float64
	Y       float64
	Width   float64
	Height  float64
	Speed   float64
	TargetX float64
	TargetY float64
	Moving  bool
}

type Particle struct {
	X       float64
	Y       float64
	VX      float64
	VY      float64
	Life    float64
	MaxLife float64
	Color   string
	Size    float64
}

type CreatureTemplate struct {
	Type      CreatureType
	Name      string
	Color     string
	BaseValue int
	MinRarity Rarity
	MaxSpeed  float64
	Width     float64
	Height    float64
}

var CreatureTemplates = []CreatureTemplate{
	{Type: CreatureCrab, Name: "螃蟹", Color: "#FF6B6B", BaseValue: 10, MinRarity: Common, MaxSpeed: 0.5, Width: 30, Height: 25},
	{Type: CreatureShell, Name: "贝壳", Color: "#FFD93D", BaseValue: 15, MinRarity: Common, MaxSpeed: 0.0, Width: 25, Height: 20},
	{Type: CreatureStarfish, Name: "海星", Color: "#FF8C42", BaseValue: 20, MinRarity: Common, MaxSpeed: 0.2, Width: 28, Height: 28},
	{Type: CreatureJellyfish, Name: "水母", Color: "#C471ED", BaseValue: 30, MinRarity: Uncommon, MaxSpeed: 0.3, Width: 35, Height: 40},
	{Type: CreatureOctopus, Name: "章鱼", Color: "#4A90E2", BaseValue: 50, MinRarity: Rare, MaxSpeed: 0.4, Width: 40, Height: 35},
}

var RarityMultipliers = map[Rarity]float64{
	Common:    1.0,
	Uncommon:  1.5,
	Rare:      2.0,
	Epic:      3.0,
	Legendary: 5.0,
}

var RarityColors = map[Rarity]string{
	Common:    "#888888",
	Uncommon:  "#4CAF50",
	Rare:      "#2196F3",
	Epic:      "#9C27B0",
	Legendary: "#FFD700",
}

func randIntn(n int) int {
	return int(js.Global().Get("Math").Call("random").Float() * float64(n))
}

func NewCreature(id int, x, y float64, template CreatureTemplate, rarity Rarity) Entity {
	value := int(float64(template.BaseValue) * RarityMultipliers[rarity])

	creature := Entity{
		ID:       id,
		Type:     EntityCreature,
		X:        x,
		Y:        y,
		Width:    template.Width,
		Height:   template.Height,
		Color:    template.Color,
		Active:   true,
		Creature: template.Type,
		Rarity:   rarity,
		Value:    value,
	}

	if template.Type == CreatureCrab || template.Type == CreatureOctopus {
		creature.VX = (rand.Float64() - 0.5) * template.MaxSpeed * 2
		creature.VY = (rand.Float64() - 0.5) * template.MaxSpeed * 2
	}

	return creature
}

func NewParticle(x, y float64, color string) Particle {
	angle := float64(randIntn(628)) / 100.0
	speed := float64(randIntn(200))/100.0 + 1
	return Particle{
		X:       x,
		Y:       y,
		VX:      -MathCos(angle) * speed,
		VY:      -MathSin(angle) * speed,
		Life:    1.0,
		MaxLife: 1.0,
		Color:   color,
		Size:    float64(randIntn(400))/100.0 + 2,
	}
}

func (p *Player) Update(dt float64) {
	if !p.Moving {
		return
	}

	dx := p.TargetX - p.X
	dy := p.TargetY - p.Y
	dist := MathSqrt(dx*dx + dy*dy)

	if dist < p.Speed {
		p.X = p.TargetX
		p.Y = p.TargetY
		p.Moving = false
	} else {
		p.X += (dx / dist) * p.Speed
		p.Y += (dy / dist) * p.Speed
	}
}

func (e *Entity) Update(dt float64) {
	if !e.Active {
		return
	}

	e.X += e.VX
	e.Y += e.VY

	if e.Creature == CreatureCrab || e.Creature == CreatureOctopus {
		if float64(randIntn(100)) < 2.0 {
			e.VX = (float64(randIntn(200))/100.0 - 0.5) * 2
			e.VY = (float64(randIntn(200))/100.0 - 0.5) * 2
		}
	}
}

func (p *Particle) Update(dt float64) {
	p.X += p.VX
	p.Y += p.VY
	p.VY += 0.05
	p.Life -= dt * 2
	if p.Life < 0 {
		p.Life = 0
	}
}

func (e *Entity) ContainsPoint(px, py float64) bool {
	return px >= e.X-e.Width/2 && px <= e.X+e.Width/2 &&
		py >= e.Y-e.Height/2 && py <= e.Y+e.Height/2
}

func MathSqrt(x float64) float64 {
	if x <= 0 {
		return 0
	}
	guess := x / 2
	for i := 0; i < 10; i++ {
		guess = (guess + x/guess) / 2
	}
	return guess
}

func MathCos(x float64) float64 {
	x = x - float64(int(x/6.28318530718))*6.28318530718
	x2 := x * x
	result := 1.0
	term := 1.0
	for i := 1; i <= 10; i++ {
		term *= -x2 / float64((2*i-1)*(2*i))
		result += term
	}
	return result
}

func MathSin(x float64) float64 {
	return MathCos(x - 1.57079632679)
}
