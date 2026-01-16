package main

import (
	_ "embed"
	"io"
	"log"
	"net/http"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const FONT_SIZE float32 = 110.0
const SCREEN_WIDTH int32 = 955
const SCREEN_HEIGHT int32 = 955
const SPACING float32 = 0

//go:embed resources/lancer.png
var lancerBytes []byte

//go:embed resources/ralsei.png
var ralseiBytes []byte

//go:embed resources/audio.mp3
var audioBytes []byte

//go:embed resources/8bitoperator_jve.ttf
var fontBytes []byte

func getIP() (string, error) {
	resp, err := http.Get("https://api.ipify.org")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func main() {
	ip, err := getIP()
	if err != nil {
		log.Fatalln(err)
	}
	ip = "* " + ip

	rl.InitWindow(SCREEN_WIDTH, SCREEN_HEIGHT, "ralsei sexy pictures")
	defer rl.CloseWindow()

	refreshRate := rl.GetMonitorRefreshRate(rl.GetCurrentMonitor())
	rl.SetTargetFPS(int32(refreshRate))

	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()

	wave := rl.LoadWaveFromMemory(".mp3", audioBytes, int32(len(audioBytes)))
	sound := rl.LoadSoundFromWave(wave)
	defer rl.UnloadSound(sound)
	rl.UnloadWave(wave)
	played := false

	font := rl.LoadFontFromMemory(".ttf", fontBytes, int32(FONT_SIZE), nil)

	ralseiImage := rl.LoadImageFromMemory(".png", ralseiBytes, int32(len(ralseiBytes)))
	ralseiTexture := rl.LoadTextureFromImage(ralseiImage)
	rl.UnloadImage(ralseiImage)
	defer rl.UnloadTexture(ralseiTexture)

	lancerImage := rl.LoadImageFromMemory(".png", lancerBytes, int32(len(lancerBytes)))
	textSize := rl.MeasureTextEx(font, ip, FONT_SIZE, SPACING)
	rl.ImageDrawTextEx(lancerImage, rl.Vector2{X: (float32(SCREEN_WIDTH) - textSize.X) / 2, Y: 727}, font, ip, FONT_SIZE, SPACING, rl.White)
	lancerTexture := rl.LoadTextureFromImage(lancerImage)
	rl.UnloadImage(lancerImage)
	lancerTexture.Width = 0
	lancerTexture.Height = 0
	defer rl.UnloadTexture(lancerTexture)

	currentFrame := 0
	for !rl.WindowShouldClose() {
		currentFrame++
		if currentFrame > refreshRate {
			if !played {
				rl.PlaySound(sound)
				played = true
			}
			if lancerTexture.Width < 954 {
				lancerTexture.Width += 54
			}
			if lancerTexture.Height < 954 {
				lancerTexture.Height += 54
			}
		}
		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)
		rl.DrawTexture(ralseiTexture, SCREEN_WIDTH/2-ralseiImage.Width/2, SCREEN_HEIGHT/2-ralseiImage.Height/2, rl.White)
		rl.DrawTexture(lancerTexture, SCREEN_WIDTH/2-lancerTexture.Width/2, SCREEN_HEIGHT/2-lancerTexture.Height/2, rl.White)
		rl.EndDrawing()
		if played && !rl.IsSoundPlaying(sound) {
			break
		}
	}
}
