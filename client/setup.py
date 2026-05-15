from esp32 import NVS

nvs = NVS("env")
# 環境変数をセット
nvs.set_blob("API_KEY", b"your-api-key")
nvs.commit()

print("Saved to NVS")