from machine import Pin
import time

# 内蔵LEDは多くのボードでGPIO 2に接続されています
led = Pin(12, Pin.OUT)

while True:
    led.on()  # LEDを点灯
    time.sleep(1)
    led.off() # LEDを消灯
    time.sleep(1)