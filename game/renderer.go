package game

import (
	"syscall/js"
)

type Renderer struct {
	CanvasWidth  float64
	CanvasHeight float64
}

func NewRenderer(width, height float64) *Renderer {
	return &Renderer{
		CanvasWidth:  width,
		CanvasHeight: height,
	}
}

func (r *Renderer) Render(game *Game) {
	r.RenderBackground(game)
	r.RenderEntities(game)
	r.RenderParticles(game)
	r.RenderUI(game)
}

func (r *Renderer) RenderBackground(game *Game) {
	sandColor := InterpolateColor([]byte{237, 201, 175}, []byte{210, 180, 140}, game.Tide)
	DrawRect(0, 0, r.CanvasWidth, r.CanvasHeight, sandColor)

	waterHeight := game.Tide * r.CanvasHeight * 0.3
	DrawRect(0, 0, r.CanvasWidth, waterHeight, "#4A90E2")

	for i := 0; i < 5; i++ {
		waveY := waterHeight + float64(i)*5
		waveOffset := MathSin(game.Time*2+float64(i)*0.5) * 10
		DrawWave(waveY+waveOffset, "#64B5F6")
	}
}

func (r *Renderer) RenderEntities(game *Game) {
	for _, entity := range game.Entities {
		if !entity.Active {
			continue
		}

		rarityColor := RarityColors[entity.Rarity]
		DrawEntity(entity, rarityColor)

		if entity.Rarity >= Rare {
			DrawGlow(entity.X, entity.Y, entity.Width, entity.Height, rarityColor)
		}
	}

	DrawPlayer(game.Player)
}

func (r *Renderer) RenderParticles(game *Game) {
	for _, particle := range game.Particles {
		alpha := particle.Life
		DrawCircle(particle.X, particle.Y, particle.Size*alpha, particle.Color, alpha)
	}
}

func (r *Renderer) RenderUI(game *Game) {
	DrawRect(0, 0, r.CanvasWidth, 50, "rgba(0, 0, 0, 0.5)")

	DrawText("分数："+Itoa(game.Score), 10, 30, "#FFFFFF", 20)

	tideLabel := "潮汐："
	if game.Tide > 0.5 {
		tideLabel += "涨潮"
	} else {
		tideLabel += "退潮"
	}
	DrawText(tideLabel, r.CanvasWidth-150, 30, "#FFFFFF", 20)

	tideBarWidth := 200.0
	tideBarHeight := 10.0
	tideBarX := r.CanvasWidth - 150
	tideBarY := 35.0
	DrawRect(tideBarX, tideBarY, tideBarWidth, tideBarHeight, "#333333")
	DrawRect(tideBarX, tideBarY, tideBarWidth*game.Tide, tideBarHeight, "#4A90E2")

	if game.State == StatePaused {
		DrawRect(0, 0, r.CanvasWidth, r.CanvasHeight, "rgba(0, 0, 0, 0.7)")
		DrawText("游戏暂停", r.CanvasWidth/2-50, r.CanvasHeight/2, "#FFFFFF", 30)
	}

	r.RenderAchievements(game)
}

func (r *Renderer) RenderAchievements(game *Game) {
	y := 60.0
	for id, unlocked := range game.Achievements {
		if unlocked {
			DrawText("🏆 "+id, 10, y, "#FFD700", 16)
			y += 20
		}
	}
}

func DrawRect(x, y, width, height float64, color string) {
	CanvasFillRect(x, y, width, height, color)
}

func DrawCircle(x, y, radius float64, color string, alpha float64) {
	CanvasFillCircle(x, y, radius, color, alpha)
}

func DrawEntity(entity Entity, rarityColor string) {
	switch entity.Creature {
	case CreatureCrab:
		DrawCrab(entity)
	case CreatureShell:
		DrawShell(entity)
	case CreatureStarfish:
		DrawStarfish(entity)
	case CreatureJellyfish:
		DrawJellyfish(entity)
	case CreatureOctopus:
		DrawOctopus(entity)
	}

	strokeWidth := 2.0
	if entity.Rarity == Legendary {
		strokeWidth = 4.0
	}
	CanvasStrokeCircle(entity.X, entity.Y, entity.Width/2+2, rarityColor, strokeWidth)
}

func DrawCrab(entity Entity) {
	CanvasFillEllipse(entity.X, entity.Y, entity.Width/2, entity.Height/2, entity.Color)
	CanvasFillCircle(entity.X-entity.Width/3, entity.Y-entity.Height/4, 4, "#000000", 1.0)
	CanvasFillCircle(entity.X+entity.Width/3, entity.Y-entity.Height/4, 4, "#000000", 1.0)
}

func DrawShell(entity Entity) {
	CanvasFillArc(entity.X, entity.Y, entity.Width/2, 3.14, 0, entity.Color)
}

func DrawStarfish(entity Entity) {
	for i := 0; i < 5; i++ {
		angle := float64(i) * 1.256
		armX := entity.X + MathCos(angle)*entity.Width/3
		armY := entity.Y + MathSin(angle)*entity.Height/3
		CanvasFillCircle(armX, armY, 6, entity.Color, 1.0)
	}
	CanvasFillCircle(entity.X, entity.Y, 8, entity.Color, 1.0)
}

func DrawJellyfish(entity Entity) {
	CanvasFillCircle(entity.X, entity.Y-entity.Height/6, entity.Width/2, entity.Color, 1.0)
	for i := 0; i < 5; i++ {
		tentacleX := entity.X - entity.Width/4 + float64(i)*(entity.Width/4)
		CanvasFillRect(tentacleX-1, entity.Y, 2, entity.Height/3, entity.Color)
	}
}

func DrawOctopus(entity Entity) {
	CanvasFillCircle(entity.X, entity.Y, entity.Width/2, entity.Color, 1.0)
	for i := 0; i < 8; i++ {
		angle := float64(i) * 0.785
		armX := entity.X + MathCos(angle)*entity.Width/3
		armY := entity.Y + MathSin(angle)*entity.Height/3
		CanvasFillCircle(armX, armY, 5, entity.Color, 1.0)
	}
}

func DrawPlayer(player Player) {
	CanvasFillCircle(player.X, player.Y, player.Width/2, "#2E7D32", 1.0)
	CanvasFillCircle(player.X-5, player.Y-5, 4, "#000000", 1.0)
	CanvasFillCircle(player.X+5, player.Y-5, 4, "#000000", 1.0)

	if player.Moving {
		DrawArrow(player.X, player.Y+player.Height/2, player.TargetX, player.TargetY)
	}
}

func DrawArrow(fromX, fromY, toX, toY float64) {
	dx := toX - fromX
	dy := toY - fromY
	dist := MathSqrt(dx*dx + dy*dy)
	if dist < 1 {
		return
	}

	arrowSize := 10.0
	endX := fromX + (dx/dist)*(dist-arrowSize)
	endY := fromY + (dy/dist)*(dist-arrowSize)

	CanvasStrokeLine(fromX, fromY, endX, endY, "#2E7D32", 2)

	angle := MathAtan2(dy, dx)
	leftX := endX - arrowSize*MathCos(angle-0.5)
	leftY := endY - arrowSize*MathSin(angle-0.5)
	rightX := endX - arrowSize*MathCos(angle+0.5)
	rightY := endY - arrowSize*MathSin(angle+0.5)

	CanvasFillTriangle(endX, endY, leftX, leftY, rightX, rightY, "#2E7D32")
}

func DrawGlow(x, y, width, height float64, color string) {
	for i := 3; i > 0; i-- {
		CanvasStrokeCircle(x, y, width/2+float64(i)*2, color, float64(i))
	}
}

func DrawWave(y float64, color string) {
	points := make([]float64, 0)
	for x := 0.0; x < 800; x += 20 {
		waveY := y + MathSin(x*0.02)*5
		points = append(points, x, waveY)
	}
	CanvasStrokeLines(points, color, 2)
}

func DrawText(text string, x, y float64, color string, size float64) {
	CanvasFillText(text, x, y, color, size)
}

func InterpolateColor(color1, color2 []byte, t float64) string {
	r := byte(float64(color1[0]) + (float64(color2[0])-float64(color1[0]))*t)
	g := byte(float64(color1[1]) + (float64(color2[1])-float64(color1[1]))*t)
	b := byte(float64(color1[2]) + (float64(color2[2])-float64(color1[2]))*t)
	return FormatColor(r, g, b)
}

func FormatColor(r, g, b byte) string {
	return "#" + ToHex(r) + ToHex(g) + ToHex(b)
}

func ToHex(n byte) string {
	hexChars := "0123456789ABCDEF"
	return string([]byte{hexChars[n/16], hexChars[n%16]})
}

func Itoa(n int) string {
	if n == 0 {
		return "0"
	}

	negative := false
	if n < 0 {
		negative = true
		n = -n
	}

	digits := make([]byte, 0)
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}

	if negative {
		digits = append([]byte{'-'}, digits...)
	}

	return string(digits)
}

func MathAtan2(dy, dx float64) float64 {
	if dx > 0 {
		return MathAtan(dy / dx)
	} else if dx < 0 {
		if dy >= 0 {
			return MathAtan(dy/dx) + 3.14159
		} else {
			return MathAtan(dy/dx) - 3.14159
		}
	} else {
		if dy > 0 {
			return 1.57079
		} else if dy < 0 {
			return -1.57079
		} else {
			return 0
		}
	}
}

func MathAtan(x float64) float64 {
	x2 := x * x
	result := x
	term := x
	for i := 1; i <= 10; i++ {
		term *= -x2 * float64(2*i-1) / float64(2*i+1)
		result += term
	}
	return result
}

// Canvas API 绑定 (在 JavaScript 中实现)
func CanvasFillRect(x, y, width, height float64, color string) {
	js.Global().Get("ctx").Call("fillRect", x, y, width, height)
	js.Global().Get("ctx").Set("fillStyle", color)
}

func CanvasFillCircle(x, y, radius float64, color string, alpha float64) {
	js.Global().Get("ctx").Call("beginPath")
	js.Global().Get("ctx").Call("arc", x, y, radius, 0, 6.28318530718)
	js.Global().Get("ctx").Set("fillStyle", color)
	js.Global().Get("ctx").Call("fill")
}

func CanvasStrokeCircle(x, y, radius float64, color string, width float64) {
	js.Global().Get("ctx").Call("beginPath")
	js.Global().Get("ctx").Call("arc", x, y, radius, 0, 6.28318530718)
	js.Global().Get("ctx").Set("strokeStyle", color)
	js.Global().Get("ctx").Set("lineWidth", width)
	js.Global().Get("ctx").Call("stroke")
}

func CanvasFillEllipse(x, y, rx, ry float64, color string) {
	js.Global().Get("ctx").Call("beginPath")
	js.Global().Get("ctx").Call("ellipse", x, y, rx, ry, 0, 0, 6.28318530718)
	js.Global().Get("ctx").Set("fillStyle", color)
	js.Global().Get("ctx").Call("fill")
}

func CanvasFillArc(x, y, radius, startAngle, endAngle float64, color string) {
	js.Global().Get("ctx").Call("beginPath")
	js.Global().Get("ctx").Call("arc", x, y, radius, startAngle, endAngle)
	js.Global().Get("ctx").Set("fillStyle", color)
	js.Global().Get("ctx").Call("fill")
}

func CanvasStrokeLine(x1, y1, x2, y2 float64, color string, width float64) {
	js.Global().Get("ctx").Call("beginPath")
	js.Global().Get("ctx").Call("moveTo", x1, y1)
	js.Global().Get("ctx").Call("lineTo", x2, y2)
	js.Global().Get("ctx").Set("strokeStyle", color)
	js.Global().Get("ctx").Set("lineWidth", width)
	js.Global().Get("ctx").Call("stroke")
}

func CanvasFillTriangle(x1, y1, x2, y2, x3, y3 float64, color string) {
	js.Global().Get("ctx").Call("beginPath")
	js.Global().Get("ctx").Call("moveTo", x1, y1)
	js.Global().Get("ctx").Call("lineTo", x2, y2)
	js.Global().Get("ctx").Call("lineTo", x3, y3)
	js.Global().Get("ctx").Call("closePath")
	js.Global().Get("ctx").Set("fillStyle", color)
	js.Global().Get("ctx").Call("fill")
}

func CanvasStrokeLines(points []float64, color string, width float64) {
	if len(points) < 2 {
		return
	}
	js.Global().Get("ctx").Call("beginPath")
	js.Global().Get("ctx").Call("moveTo", points[0], points[1])
	for i := 2; i < len(points); i += 2 {
		js.Global().Get("ctx").Call("lineTo", points[i], points[i+1])
	}
	js.Global().Get("ctx").Set("strokeStyle", color)
	js.Global().Get("ctx").Set("lineWidth", width)
	js.Global().Get("ctx").Call("stroke")
}

func CanvasFillText(text string, x, y float64, color string, size float64) {
	js.Global().Get("ctx").Set("fillStyle", color)
	js.Global().Get("ctx").Set("font", Itoa(int(size))+"px Arial")
	js.Global().Get("ctx").Call("fillText", text, x, y)
}
