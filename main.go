package main

import (
	//"fmt"
	"embed"
	"image"
	_ "image/png"
	"log"
	"math"
	"math/rand"
	"time"

	// "os"
	//"math"

	// "github.com/gohugoio/hugo/tpl/time"
	"github.com/hajimehoshi/ebiten/v2"
)
const(
	ScreenWidth=800;
	ScreenHeight=600;
)
var cnt=0;
var trackMeteor=map[int][]float64{};
type Vector struct{
	X float64;
	Y float64;
}
type Timer struct{
	tagetTicks int;
	currentTicks int;
}
func Normalize(xy float64)float64{
	// if v.X>=0{
	// 	v.X=1
	// }
	// if v.X<0{
	// 	v.X=-1
	// }
	// if v.Y>=0{
	// 	v.Y=1
	// }
	// if v.Y<0{
	// 	v.Y=-1
	// }
	// return &Vector{
	// 	X:(v.X/math.Abs(v.X)),
	// 	Y:(v.Y/math.Abs(v.Y)),
	// }
	return xy/math.Abs(xy)
}

type Rect struct{
	X float64;
	Y float64;
	Width float64;
	Height float64;
}
func NewRect(x,y,width,height float64)Rect{
	return Rect{
		X:x,
		Y:y,
		Width: width,
		Height: height,
	}
}
func(r Rect)MaxX() float64{
	return r.Width+r.X
}
func(r Rect)MaxY() float64{
	return r.Height+r.Y
}
func(r1 Rect)Intersect(r2 Rect)bool{
	return r1.X<=r2.MaxX()&&r2.X<=r1.MaxX()&&r1.Y<=r2.MaxY()&&r2.Y<=r1.MaxY()
}

func IntializingPos()Vector{
var theta=rand.Float64()*2*math.Pi
var r=float64(ScreenWidth/2)
var currentPosition=Vector{
	X:target.X+r*float64(math.Cos(theta)),
	Y:target.Y+r*float64(math.Sin(theta)),
}
return currentPosition
}

// func Intersection(meteors []*Meteor,bullet []*Bullet,i int,j int){
// 	meteors=append(meteors[:i],meteors[i+1:]... )
// 	bullet=append(bullet[:j],bullet[j+1:]... )
// }

func NewTimer(d time.Duration)*Timer{
	return &Timer{
		tagetTicks: int(d.Milliseconds())*ebiten.TPS()/1000,
		currentTicks: 0,
	}
}
func(t *Timer)UpdateTimer(){
	if t.currentTicks<t.tagetTicks{
		t.currentTicks++
	}
}
func(t *Timer)IsReady()bool{
	return t.currentTicks>=t.tagetTicks
}
func(t *Timer)Reset(){
	t.currentTicks=0;
}
//go:embed assets/*
var assets embed.FS
// var filePath=`assets/playerShip1_blue.png`
var PlayerSprite=mustLoadImage("assets/player.png")
var BulletSprite=mustLoadImage("assets/laserBlue03.png")

var MeteorSprites []*ebiten.Image;

func downloadMeteor(){
	files,err:=assets.ReadDir("assets/meteors")
	if err!=nil{
		log.Fatal("unable to download the meteors")
	}
	for _,fs:=range files{
		MeteorSprites=append(MeteorSprites, mustLoadImage("assets/meteors/"+fs.Name()))
	}
}

type Meteor struct{
	position Vector;
	rotation float64;
	sprite *ebiten.Image
}

func NewMeteor()*Meteor{
// 	if len(MeteorSprites)==0{
// 		files,err:=assets.ReadDir("assets/meteors")
// 	if err!=nil{
// 		log.Fatal("unable to download the meteors")
// 	}
// 	for _,fs:=range files{
// 		MeteorSprites=append(MeteorSprites, mustLoadImage("assets/meteors/"+fs.Name()))
// 	}
//   }
	meteorsprite:=MeteorSprites[rand.Intn(len(MeteorSprites))]
	var currentPosition=IntializingPos()
	return &Meteor{
		position:Vector{X:currentPosition.X,Y:currentPosition.Y},
		sprite: meteorsprite,
	}
}

type Bullet struct{
	position Vector;
	rotation float64
	sprite *ebiten.Image;
	movement Vector;
}
func NewBullet(p *Player)*Bullet{
	// return &Bullet{
	// 	position:Vector{X:0,Y:0},
	// 	sprite:BulletSprite,
	// }
	const bulletSpawnOffset=50.0
	speed:=5.0
	bounds:=p.sprite.Bounds()
	halfW:=float64(bounds.Dx())/2;
	halfH:=float64(bounds.Dy())/2;
	// return&Bullet{
	// 	position:Vector{X:p.position.X+halfW+math.Sin(p.rotation)*bulletSpawnOffset,
	// 		Y:p.position.Y+halfH+math.Cos(p.rotation)*-bulletSpawnOffset,
	// 	},
	// 	rotation:p.rotation,
	// 	sprite:BulletSprite,
	// }
	bulletPos:=Vector{
		X:p.position.X+halfW+math.Sin(p.rotation)*bulletSpawnOffset,
		Y:p.position.Y+halfH+math.Cos(p.rotation)*-bulletSpawnOffset,
	}
	bulletMove:=Vector{
		X:math.Sin(p.rotation)*speed,
		Y:math.Cos(p.rotation)*-speed,
	}
	return &Bullet{
		position: Vector{X:bulletPos.X,Y:bulletPos.Y},
		rotation:p.rotation,
		sprite:BulletSprite,
		movement: Vector{X:bulletMove.X,Y:bulletMove.Y},
	}
}

func(b *Bullet)Update(){
	// var velocity=0.25+rand.Float64()*3.5
	//var speed=2.0
	b.position.X+=b.movement.X
	b.position.Y+=b.movement.Y
}

func(b *Bullet)Draw(screen *ebiten.Image){
	op:=&ebiten.DrawImageOptions{}
	bounds:=b.sprite.Bounds()
	halfW:=bounds.Dx()/2
	halfH:=bounds.Dy()/2
	op.GeoM.Translate(-float64(halfW),-float64(halfH))
	op.GeoM.Rotate(b.rotation)
	op.GeoM.Translate(float64(halfW),float64(halfH))
	op.GeoM.Translate(b.position.X,b.position.Y)
	screen.DrawImage(b.sprite,op)
}

func(b *Bullet)Collider()Rect{
	return NewRect(
		b.position.X,
		b.position.Y,
		float64(b.sprite.Bounds().Dx()),
		float64(b.sprite.Bounds().Dy()),
	)
}

func mustLoadImage(ImagePath string) *ebiten.Image{
	fs,err:=assets.Open(ImagePath)
	if err!=nil{
		log.Fatal(err)
	}
	defer fs.Close()
	picture,_,Err:=image.Decode(fs)
	if Err!=nil{
		log.Fatal(Err)
	}
	return ebiten.NewImageFromImage(picture)
}

type Player struct{
	position Vector;
	sprite *ebiten.Image;
	rotation float64;
}

func NewPlayer()*Player{
	sprite:=PlayerSprite
	bounds:=sprite.Bounds()
	img_x:=(bounds.Dx())/2
	img_y:=(bounds.Dy())/2
	new_x:=ScreenWidth/2-img_x
	new_y:=ScreenHeight/2-img_y
	return &Player{
		position: Vector{X:float64(new_x),Y:float64(new_y)},
		sprite:PlayerSprite,
	}
}

func(p *Player)Update(){
	//Updating the game state for the player...
	speed:=5.0;
	angularSpeed:=math.Pi/float64(ebiten.TPS())
	if ebiten.IsKeyPressed(ebiten.KeyLeft){
		p.rotation-=angularSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight){
		p.rotation+=angularSpeed
	}
	if(ebiten.IsKeyPressed(ebiten.KeyUp)){
		p.position.X+=math.Sin(p.rotation)*speed;
		p.position.Y+=math.Cos(p.rotation)*-speed;
	}
	if(ebiten.IsKeyPressed(ebiten.KeyDown)){
		p.position.X+=math.Sin(p.rotation)*speed;
		p.position.Y+=math.Cos(p.rotation)*speed;
	}
}

func(p *Player)Draw(screen *ebiten.Image){
	op:=&ebiten.DrawImageOptions{}
	bounds:=p.sprite.Bounds()
	halfW:=bounds.Dx()/2;
	halfH:=bounds.Dy()/2;
	op.GeoM.Translate(-float64(halfW),-float64(halfH))
	op.GeoM.Rotate(p.rotation)
	op.GeoM.Translate(float64(halfW),float64(halfH))
	op.GeoM.Translate(p.position.X,p.position.Y)
	screen.DrawImage(p.sprite,op)
}

func(p *Player)Collider()Rect{
	return NewRect(
		p.position.X,
		p.position.Y,
		float64(p.sprite.Bounds().Dx()),
		float64(p.sprite.Bounds().Dy()),
	)
}

//logic for drawing meteors
var target=Vector{
	X:ScreenWidth/2,
	Y:ScreenHeight/2,
}
var velocity=0.25+rand.Float64()*3.5
// var currentPosition=IntializingPos()
// var direction=Vector{
// 	X:target.X-currentPosition.X,
// 	Y:target.Y-currentPosition.Y,
// }
// var normalizedVector=Normalize(direction)
// var movement=Vector{
// 	X:velocity*normalizedVector.X,
// 	Y:velocity*normalizedVector.Y,
//}
var rotationSpeed=-0.02+rand.Float64()*0.04
func(m *Meteor)Update(intPos_x float64,intPos_y float64){
	//updating metors
	// if m.position.X==0&&m.position.Y==0{
	// 	var currentPosition=IntializingPos()
	// 	m.position.X=currentPosition.X
	// 	m.position.Y=currentPosition.Y
	// }
	// var direction=Vector{
	// 	X:target.X-m.position.X,
	// 	Y:target.Y-m.position.Y,
	// }
	// var normalizedVector=Normalize(direction)
	// var movement=Vector{
	// 	X:velocity*normalizedVector.X,
	// 	Y:velocity*normalizedVector.Y, 
	// }
	m.position.X+=Normalize(target.X-intPos_x)*velocity
	m.position.Y+=Normalize(target.Y-intPos_y)*velocity
	m.rotation+=rotationSpeed
}

func(m *Meteor)Draw(screen *ebiten.Image){
	op:=&ebiten.DrawImageOptions{}
	var meteorBounds=m.sprite.Bounds()
	var halfW=meteorBounds.Dx()/2;
	var halfH=meteorBounds.Dy()/2;
	op.GeoM.Translate(-float64(halfW),-float64(halfH))
	op.GeoM.Rotate(m.rotation)
	op.GeoM.Translate(float64(halfW),float64(halfH))
	op.GeoM.Translate(m.position.X,m.position.Y)
	screen.DrawImage(m.sprite,op)
}

// func(b *Bullet)UpdateOnLoad(p *Player){
// 	const bulletSpawnOffset=50.0;
// 	bounds:=p.sprite.Bounds()
// 	halfW:=float64(bounds.Dx())/2;
// 	halfH:=float64(bounds.Dy())/2;
// 	b.position.X=halfW+math.Sin(p.rotation)*bulletSpawnOffset
// 	b.position.Y=halfH+math.Cos(p.rotation)*-bulletSpawnOffset
// }

func(m *Meteor)Collider()Rect{
	return NewRect(
		m.position.X,
		m.position.Y,
		float64(m.sprite.Bounds().Dx()),
		float64(m.sprite.Bounds().Dy()),
	)
}

type Game struct{
	//pos Vector;
	player *Player;
	meteorSpawnTimer *Timer
	meteors []*Meteor
	bulletSpawnTimer *Timer
	bullet []*Bullet
}

func(g *Game)Update() error{
	// var speedX=5.0;
	// var speedY=5.0;
	// // g.pos.X+=speedX;
	// // g.pos.Y+=speedY;
	// if ebiten.IsKeyPressed(ebiten.KeyDown){
	// 	g.pos.Y+=speedY;
	// }
	// if ebiten.IsKeyPressed(ebiten.KeyUp){
	// 	g.pos.Y-=speedY;
	// }
	// if ebiten.IsKeyPressed(ebiten.KeyRight){
	// 	g.pos.X+=speedX;
	// }
	// if ebiten.IsKeyPressed(ebiten.KeyLeft){
	// 	g.pos.X-=speedX;
	// }
	g.player.Update()
	g.meteorSpawnTimer.UpdateTimer()
	if g.meteorSpawnTimer.IsReady(){
		g.meteorSpawnTimer.Reset()
		m:=NewMeteor()
		g.meteors=append(g.meteors, m)
		cnt=cnt+1
		trackMeteor[cnt]=append(trackMeteor[cnt], m.position.X,m.position.Y)
	}
	for idx,met:=range g.meteors{
		met.Update(trackMeteor[idx+1][0],trackMeteor[idx+1][1])
	}
	g.bulletSpawnTimer.UpdateTimer()
	if g.bulletSpawnTimer.IsReady(){
		g.bulletSpawnTimer.Reset()
		if ebiten.IsKeyPressed(ebiten.KeySpace){
			bullet:=NewBullet(g.player)
			g.bullet=append(g.bullet, bullet)
		}
	}
		// var activeBullets []*Bullet=g.bullet
	for _,bullet:=range g.bullet{
		// if (bullet.position.X>ScreenWidth||bullet.position.X<(-ScreenWidth)||bullet.position.Y>ScreenHeight||bullet.position.Y<(-ScreenHeight)){
		// 	activeBullets=append(activeBullets[:idx],activeBullets[idx+1:]... )
		// }else{
		// 	bullet.Update()
		// }
		bullet.Update()
	}
	// g.bullet=activeBullets
	for i,met:=range g.meteors{
		for j,bull:=range g.bullet{
			if met.Collider().Intersect(bull.Collider()){
				// Intersection(g.meteors,g.bullet,i,j)
				g.meteors=append(g.meteors[:i],g.meteors[i+1:]... )
	            g.bullet=append(g.bullet[:j],g.bullet[j+1:]... )
			}
		}
	}
	for _,met:=range g.meteors{
		if met.Collider().Intersect(g.player.Collider()){
			g.Reset();
		}
	}
	return nil
}

func(g *Game)Draw(screen *ebiten.Image){
	// fmt.Println("hello world")
	// op:=&ebiten.DrawImageOptions{}
	// // for i:=0.1;i<=1;i++{
	// // 	op.GeoM.Translate(100*i,50*i)
	// // }
	// op.GeoM.Translate(g.pos.X,g.pos.Y)
	// screen.DrawImage(PlayerSprite,op)
	g.player.Draw(screen)
	for _,met:=range g.meteors{
		met.Draw(screen)
	}
	for _,bullet:=range g.bullet{
		bullet.Draw(screen)
	}
}

func(g *Game)Layout(outsideWidth,outsideHeight int)(int,int){
	return ScreenWidth,ScreenHeight
}

func(g *Game)Reset(){
	g.player=NewPlayer();
	g.meteors=nil;
	g.bullet=nil;
}

func main(){
	// game:=&Game{pos:Vector{X:0,Y:0}}
	downloadMeteor()
	game:=&Game{player:NewPlayer(),meteorSpawnTimer: NewTimer(2*time.Second),bulletSpawnTimer:NewTimer(250*time.Millisecond)}
	err:=ebiten.RunGame(game)
	if err!=nil{
		log.Fatal(err)
	}
}