TINYGO := tinygo
# TARGET := teensy41
TARGET := pico
SOURCE := .
OUT    := firmware.hex
BUILD_FLAGS  := -gc=conservative -scheduler=tasks -serial=uart
FLASH_FLAGS  := 

.PHONY: all info build flash clean

all: build

info: 
	$(TINYGO) info $(TARGET)

build: 
# 	$(TINYGO) build -target=$(TARGET) $(BUILD_FLAGS) -o $(OUT) $(SOURCE)
	tinygo build -target=$(TARGET) $(BUILD_FLAGS) -o /tmp/firmware.uf2 $(SOURCE)

flash: 
# 	$(TINYGO) flash -target=$(TARGET) $(FLASH_FLAGS) $(SOURCE)
	picotool reboot -f -u || true
	picotool load -x /tmp/firmware.uf2

clean:
	rm -f $(OUT)