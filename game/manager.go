package game

type GameState int

const (
	StateMenu GameState = iota
	StatePlaying
	StatePaused
)

type Game struct {
	State        GameState
	Width        float64
	Height       float64
	Player       Player
	Entities     []Entity
	Particles    []Particle
	NextID       int
	Score        int
	Collected    map[CreatureType]int
	Tide         float64
	TideDir      float64
	Time         float64
	LastSpawn    float64
	Achievements map[string]bool
	ClickX       float64
	ClickY       float64
	Clicking     bool
}

func NewGame(width, height float64) *Game {
	game := &Game{
		State:  StateMenu,
		Width:  width,
		Height: height,
		Player: Player{
			X:      width / 2,
			Y:      height / 2,
			Width:  40,
			Height: 40,
			Speed:  5,
		},
		Entities:     make([]Entity, 0),
		Particles:    make([]Particle, 0),
		NextID:       1,
		Score:        0,
		Collected:    make(map[CreatureType]int),
		Tide:         0.5,
		TideDir:      0.01,
		Achievements: make(map[string]bool),
	}

	for i := 0; i < int(CreatureCount); i++ {
		game.Collected[CreatureType(i)] = 0
	}

	return game
}

func (g *Game) Update(dt float64) {
	if g.State != StatePlaying {
		return
	}

	g.Time += dt

	g.Player.Update(dt)
	for i := range g.Entities {
		g.Entities[i].Update(dt)
	}

	for i := len(g.Particles) - 1; i >= 0; i-- {
		g.Particles[i].Update(dt)
		if g.Particles[i].Life <= 0 {
			g.Particles = append(g.Particles[:i], g.Particles[i+1:]...)
		}
	}

	for i := len(g.Entities) - 1; i >= 0; i-- {
		if !g.Entities[i].Active {
			g.Entities = append(g.Entities[:i], g.Entities[i+1:]...)
			continue
		}

		if g.Entities[i].Creature == CreatureShell {
			continue
		}

		if g.Entities[i].X < 0 || g.Entities[i].X > g.Width {
			g.Entities[i].VX *= -1
		}
		if g.Entities[i].Y < 0 || g.Entities[i].Y > g.Height {
			g.Entities[i].VY *= -1
		}
	}

	g.Tide += g.TideDir
	if g.Tide >= 1.0 || g.Tide <= 0.0 {
		g.TideDir *= -1
	}

	if g.Time-g.LastSpawn > 2.0 {
		g.SpawnCreature()
		g.LastSpawn = g.Time
	}

	if g.Clicking {
		g.HandleClick(g.ClickX, g.ClickY)
		g.Clicking = false
	}

	g.CheckAchievements()
}

func (g *Game) SpawnCreature() {
	maxCreatures := 10
	if len(g.Entities) >= maxCreatures {
		return
	}

	x := float64(randIntn(int(g.Width-60))) + 30
	y := float64(randIntn(int(g.Height-60))) + 30

	templateIdx := randIntn(len(CreatureTemplates))
	template := CreatureTemplates[templateIdx]

	rarity := g.RollRarity(g.Tide)

	creature := NewCreature(g.NextID, x, y, template, rarity)
	g.Entities = append(g.Entities, creature)
	g.NextID++
}

func (g *Game) RollRarity(tide float64) Rarity {
	randVal := float64(randIntn(1000)) / 1000.0

	if tide > 0.8 {
		if randVal < 0.05 {
			return Legendary
		} else if randVal < 0.15 {
			return Epic
		} else if randVal < 0.3 {
			return Rare
		} else if randVal < 0.5 {
			return Uncommon
		}
	} else if tide < 0.2 {
		if randVal < 0.03 {
			return Epic
		} else if randVal < 0.1 {
			return Rare
		} else if randVal < 0.25 {
			return Uncommon
		}
	}

	if randVal < 0.6 {
		return Common
	} else if randVal < 0.8 {
		return Uncommon
	} else if randVal < 0.9 {
		return Rare
	} else if randVal < 0.97 {
		return Epic
	}
	return Legendary
}

func (g *Game) HandleClick(x, y float64) {
	clicked := false
	for i := range g.Entities {
		if g.Entities[i].ContainsPoint(x, y) && g.Entities[i].Active {
			g.CollectCreature(i)
			clicked = true
			break
		}
	}

	if !clicked {
		g.Player.TargetX = x
		g.Player.TargetY = y
		g.Player.Moving = true
	}
}

func (g *Game) CollectCreature(index int) {
	entity := &g.Entities[index]
	entity.Active = false

	g.Score += entity.Value
	g.Collected[entity.Creature]++

	for i := 0; i < 10; i++ {
		g.Particles = append(g.Particles, NewParticle(entity.X, entity.Y, entity.Color))
	}

	entity.VX = 0
	entity.VY = 0
}

func (g *Game) CheckAchievements() {
	achievements := []struct {
		ID    string
		Check func() bool
	}{
		{"first_catch", func() bool {
			total := 0
			for _, count := range g.Collected {
				total += count
			}
			return total >= 1
		}},
		{"crab_master", func() bool {
			return g.Collected[CreatureCrab] >= 10
		}},
		{"shell_collector", func() bool {
			return g.Collected[CreatureShell] >= 10
		}},
		{"rare_hunter", func() bool {
			return g.Collected[CreatureJellyfish] >= 5 || g.Collected[CreatureOctopus] >= 3
		}},
		{"legendary", func() bool {
			return false
		}},
	}

	for _, ach := range achievements {
		if !g.Achievements[ach.ID] && ach.Check() {
			g.Achievements[ach.ID] = true
		}
	}
}

func (g *Game) Start() {
	g.State = StatePlaying
	g.Score = 0
	g.Time = 0
	g.Tide = 0.5
	g.Entities = make([]Entity, 0)
	g.Particles = make([]Particle, 0)
	g.Achievements = make(map[string]bool)
	for i := 0; i < int(CreatureCount); i++ {
		g.Collected[CreatureType(i)] = 0
	}
}

func (g *Game) Pause() {
	if g.State == StatePlaying {
		g.State = StatePaused
	}
}

func (g *Game) Resume() {
	if g.State == StatePaused {
		g.State = StatePlaying
	}
}
