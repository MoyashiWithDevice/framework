from machine import Pin
from esp32 import NVS
import time

def get_env(key):
    buf = bytearray(128)
    length = nvs.get_blob(key, buf)
    return buf[:length].decode()

nvs = NVS("env")
# 環境変数を取得
API_KEY = get_env("API_KEY")


# 内蔵LEDは多くのボードでGPIO 2に接続されています
led = Pin(12, Pin.OUT)

while True:
    led.on()  # LEDを点灯
    time.sleep(1)
    led.off() # LEDを消灯
    time.sleep(1)