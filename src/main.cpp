#define CPPHTTPLIB_OPENSSL_SUPPORT
#include "httplib.h"
#include "obfuscate.h"
#include "raylib.h"

#include "../resources/audio.h"
#include "../resources/font.h"
#include "../resources/lancer.h"
#include "../resources/ralsei.h"

static const char *IMPORTANTLINKLMAO = AY_OBFUSCATE("https://api.ipify.org");
static const float FONTSIZE = 110.0f;
static const int SCREEN_WIDTH = 955;
static const int SCREEN_HEIGHT = 955;
static const float SPACING = 0;

int main() {
  httplib::Client cli(IMPORTANTLINKLMAO);
  std::string ip;
  if (auto res = cli.Get("/")) {
    ip = "* " + res->body;
  } else {
    return 1;
  }

  InitWindow(SCREEN_WIDTH, SCREEN_HEIGHT, "ralsei sexy pictures");
  const int refreshRate{GetMonitorRefreshRate(GetCurrentMonitor())};
  SetTargetFPS(refreshRate);

  InitAudioDevice();
  const Wave wave{LoadWaveFromMemory(".mp3", audio_mp3, audio_mp3_len)};
  const Sound sound{LoadSoundFromWave(wave)};
  UnloadWave(wave);
  bool played{false};

  const Font font{LoadFontFromMemory(".ttf", __8bitoperator_jve_ttf,
                                     __8bitoperator_jve_ttf_len, FONTSIZE, NULL,
                                     0)};

  const Image ralseiImage{
      LoadImageFromMemory(".png", ralsei_png, ralsei_png_len)};
  const Texture ralseiTexture{LoadTextureFromImage(ralseiImage)};
  UnloadImage(ralseiImage);

  Image lancerImage{LoadImageFromMemory(".png", lancer_png, lancer_png_len)};
  const Vector2 textSize{MeasureTextEx(font, ip.c_str(), FONTSIZE, SPACING)};
  ImageDrawTextEx(&lancerImage, font, ip.c_str(),
                  Vector2{.x = (SCREEN_WIDTH - textSize.x) / 2, .y = 727},
                  FONTSIZE, SPACING, WHITE);
  Texture lancerTexture = {LoadTextureFromImage(lancerImage)};
  UnloadImage(lancerImage);
  lancerTexture.width = 0;
  lancerTexture.height = 0;

  int currentFrame{};
  while (!WindowShouldClose()) {
    currentFrame += 1;
    if (currentFrame > refreshRate) {
      if (!played) {
        PlaySound(sound);
        played = true;
      }
      if (lancerTexture.width < 954) {
        lancerTexture.width += 54;
      }
      if (lancerTexture.height < 954) {
        lancerTexture.height += 54;
      }
    }
    BeginDrawing();
    ClearBackground(RAYWHITE);
    DrawTexture(ralseiTexture, SCREEN_WIDTH / 2 - ralseiTexture.width / 2,
                SCREEN_HEIGHT / 2 - ralseiTexture.height / 2, WHITE);
    DrawTexture(lancerTexture, SCREEN_WIDTH / 2 - lancerTexture.width / 2,
                SCREEN_HEIGHT / 2 - lancerTexture.height / 2, WHITE);
    EndDrawing();
    if (played && !IsSoundPlaying(sound))
      break;
  }

  UnloadTexture(ralseiTexture);
  UnloadTexture(lancerTexture);
  UnloadSound(sound);
  CloseAudioDevice();
  CloseWindow();
  return 0;
}
