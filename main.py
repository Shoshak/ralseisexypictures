import os

from pyray import *
import requests

def current_ip() -> str:
    r = requests.get("https://api.ipify.org")
    return r.text

def resolve_path(rel_path: str) -> str:
    return os.path.join(os.path.dirname(__file__), rel_path)

def main():
    ip = "* " + current_ip()

    screen_width = 955
    screen_height = 955
    init_window(screen_width, screen_height, "ralsei sexy pictures")
    refresh_rate = get_monitor_refresh_rate(get_current_monitor())
    set_target_fps(refresh_rate)

    init_audio_device()
    music = load_sound(resolve_path("resources/audio.mp3"))
    played = False

    undertale_font = load_font(resolve_path("resources/8bitoperator_jve.ttf"))

    ralsei_image = load_image(resolve_path("resources/ralsei.png"))
    ralsei_texture = load_texture_from_image(ralsei_image)
    unload_image(ralsei_image)

    font_size = 110
    spacing = 0
    lancer_image = load_image(resolve_path("resources/lancer.png"))
    text_size = measure_text_ex(undertale_font, ip, font_size, spacing)
    image_draw_text_ex(lancer_image, undertale_font, ip, ((screen_width - text_size.x) / 2, 727), font_size, spacing, WHITE)
    lancer_texture = load_texture_from_image(lancer_image)
    unload_image(lancer_image)
    lancer_texture.width = 0
    lancer_texture.height = 0

    a_second = refresh_rate
    current_time = 0
    while not window_should_close():
        current_time += 1
        if current_time > a_second:
            if not played:
                play_sound(music)
                played = True
            if lancer_texture.width < 954:
                lancer_texture.width += 54
            if lancer_texture.height < 954:
                lancer_texture.height += 54
        begin_drawing()
        clear_background(RAYWHITE)
        draw_texture(ralsei_texture, screen_width // 2 - ralsei_texture.width // 2, screen_height // 2 - ralsei_texture.height // 2, WHITE)
        draw_texture(lancer_texture, screen_width // 2 - lancer_texture.width // 2, screen_height // 2 - lancer_texture.height // 2, WHITE)
        end_drawing()
        if played and not is_sound_playing(music):
            break

    unload_texture(ralsei_texture)
    unload_texture(lancer_texture)
    unload_sound(music)
    close_audio_device()
    close_window()

if __name__ == "__main__":
    main()
