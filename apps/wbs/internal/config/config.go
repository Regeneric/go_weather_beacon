package hconfig

import (
	// "github.com/Regeneric/iot-drivers/libs/e24lc01b"
	hi2c "wbs/internal/hal/i2c"
	hspi "wbs/internal/hal/spi"

	"github.com/Regeneric/iot-drivers/libs/sgp30"
	"github.com/Regeneric/iot-drivers/libs/sx126x"
)

type Config struct {
	Logging Logging
	MQTT    MQTT
	SPI     hspi.Config
	I2C     hi2c.Config
	UART    UART
	OneWire OneWire
	// SX126X  sx126x.Config
	// BME280  BME280
	// DHT     DHT
	// DS18B20 DS18B20
	// PMS5003 PMS5003
	// EEPROM e24lc01b.Group
	SGP30  sgp30.Group
	SX126X sx126x.Config
}

// ************************************************************************
// = Logging ===
// ------------------------------------------------------------------------
type Logging struct {
	LogLevel string
}

// ------------------------------------------------------------------------

// ************************************************************************
// = MQTT ===
// ------------------------------------------------------------------------
type MQTT struct {
	Enable            bool
	BrokerAddress     string
	BrokerPort        uint16
	Topic             []string
	KeepAlive         uint32
	ReconnectInterval uint32
	AutoReconnect     bool
	DeviceName        string
	Username          string
	Password          string
}

// ------------------------------------------------------------------------

// ************************************************************************
// = SPI ===
// ------------------------------------------------------------------------
type SPI struct {
	Enable  bool
	Devices map[string]SPIDevice
}

type SPIDevice struct {
	Enable      bool
	Name        string
	Speed       uint64
	Mode        uint8
	BitsPerWord int
	MOSI        string
	MISO        string
	SCK         string
	CS          string
}

// ------------------------------------------------------------------------

// ************************************************************************
// = I2C ===
// ------------------------------------------------------------------------
// type I2C struct {
// 	Enable  bool
// 	Devices map[string]I2CDevice
// }

// type I2CDevice struct {
// 	Enable bool
// 	Name   string
// 	Speed  uint32
// }

// ------------------------------------------------------------------------

// ************************************************************************
// = UART ===
// ------------------------------------------------------------------------
type UART struct {
	Enable  bool
	Devices map[string]UARTDevice
}

type UARTDevice struct {
	Enable     bool
	Name       string
	Speed      uint64
	DataLength int
	Parity     string
	StopBit    float32
	DataFlow   uint8
}

// ------------------------------------------------------------------------

// ************************************************************************
// = 1-Wire ===
// ------------------------------------------------------------------------
type OneWire struct {
	Enable  bool
	Devices map[string]OneWireDevice
}

type OneWireDevice struct {
	Enable bool
	Name   string
}

// ------------------------------------------------------------------------
