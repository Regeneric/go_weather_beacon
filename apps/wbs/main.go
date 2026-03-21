package main

import (
	hspi "wbs/internal/hal/spi"
	"wbs/internal/hlog"
	"wbs/internal/lora"

	"github.com/Regeneric/iot-drivers/libs/sx126x"
)

func main() {
	cfg := GetStaticConfig()
	println("====== SYSTEM BOOT ======")
	logger := hlog.SerialLog{LogLevel: hlog.DEBUG}

	// ************************************************************************
	// = SPI ===  TODO: automatic reconnects after failure
	// ------------------------------------------------------------------------
	spiConnections, spiClose, err := hspi.Setup(&cfg.SPI)
	if err != nil {
		logger.Error("[ MAIN ] Critical SPI init failure:", "error", err)
	} else {
		defer spiClose()
	}

	// We can do this if we need to get a single bus ot of that map
	hkSPI_0, ok := spiConnections["spi1"]
	if !ok {
		logger.Error("[ MAIN ] Missing SPI bus configuration;", "name", "spi0")
	}
	// ------------------------------------------------------------------------

	// ************************************************************************
	// = SX1262 ===  TODO: automatic reconnects after failure
	// ------------------------------------------------------------------------
	sxlog := lora.LogAdapter{Log: &logger}
	pinreg := lora.PinReg{}

	hkSX1262_0, err := sx126x.New(hkSPI_0, &cfg.SX126X, sx126x.WithLogger(sxlog), sx126x.WithPinReg(&pinreg))
	if err != nil || hkSX1262_0 == nil {
		logger.Error("[ MAIN ] Critical SX126x modem failure", "error", err)
	}

	hkLoRa_0, err := lora.New(hkSX1262_0, &cfg.SX126X)
	if err != nil {
		logger.Error("[ MAIN ] Critical LoRa mode modem failure", "error", err)
	}

	if err := lora.Setup(hkLoRa_0); err != nil {
		logger.Error("[ MAIN ] Critical LoRa mode modem setup failure", "error", err)
	} else {
		defer hkLoRa_0.Close()
	}

	// go hkLoRa_0.Run(ctx)
	// ------------------------------------------------------------------------

	// ************************************************************************
	// = I2C ===  TODO: automatic reconnects after failure
	// ------------------------------------------------------------------------
	// i2cConnections, i2cClose, err := hi2c.Setup(&cfg.I2C)
	// if err != nil {
	// 	println("[ MAIN ] Critical I2C init failure:", err.Error())
	// } else {
	// 	defer i2cClose()
	// }

	// // We can do this if we need to get a single bus ot of that map
	// hkI2C_0, ok := i2cConnections["i2c0"]
	// if !ok {
	// 	println("[ERROR] Missing I2C bus configuration;", "name", "i2c0")
	// }
	// ------------------------------------------------------------------------

	// ************************************************************************
	// = SGP30 ===  TODO: automatic reconnects after failure
	// ------------------------------------------------------------------------
	// sgp30Buses := make(map[string]sgp30.Bus)
	// for key, val := range i2cConnections {
	// 	sgp30Buses[key] = val
	// }

	// sgp30Sensors, sgp30Close, err := sgp30.Setup(sgp30Buses, &cfg.SGP30)
	// if err != nil {
	// 	println("[ MAIN ] Critical SGP30 init failure:", err.Error())
	// } else {
	// 	defer sgp30Close()
	// }

	// hkSGP30_0, ok := sgp30Sensors["sgp30_0"]
	// if !ok {
	// 	println("[ MAIN ] Missing SGP30 sensor;", "name", "sgp30_0")
	// }

	// if hkSGP30_0 != nil {
	// 	println("[ SGP ] Waiting 20 seconds for sensor to initialize...")
	// 	time.Sleep(20 * time.Second)
	// }

	// hkSGP_PRIMARY := hsgp30.SGP{HW: hkSGP30_0}
	// go hkSGP_PRIMARY.Run()
	// 'PRIMARY' IAQ baseline value: 0xA1 0xAF 0x58 0xA5 0x2A 0x54
	// ------------------------------------------------------------------------

	// ************************************************************************
	// = EEPROM ===  TODO: automatic reconnects after failure
	// ------------------------------------------------------------------------
	// eepromBuses := make(map[string]e24lc01b.Bus)
	// for key, val := range i2cConnections {
	// 	eepromBuses[key] = val
	// }

	// eepromChips, eepromClose, err := e24lc01b.Setup(eepromBuses, &cfg.EEPROM)
	// if err != nil {
	// 	println("[ MAIN ] Critical EEPROM init failure:", err.Error())
	// } else {
	// 	defer eepromClose()
	// }

	// hkEEPROM_0, ok := eepromChips["e24lc01b_0"]
	// if !ok {
	// 	println("[ MAIN ] Missing EEPROM chip;", "name", "e24lc01b_0")
	// }

	// _ = hkEEPROM_0
	// ------------------------------------------------------------------------

	// led := machine.LED
	// led.Configure(machine.PinConfig{Mode: machine.PinOutput})

	// for {
	// 	eco2, tvoc, err := hkSGP_PRIMARY.Read()
	// 	if err == nil {
	// 		println("[ MAIN ] eCO2: ", eco2, " | TVOC: ", tvoc)
	// 	}

	// 	time.Sleep(1 * time.Second)
	// }
}
