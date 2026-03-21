package main

import (
	"machine"
	hconfig "wbs/internal/config"
	hi2c "wbs/internal/hal/i2c"
	hspi "wbs/internal/hal/spi"

	"github.com/Regeneric/iot-drivers/libs/sgp30"
	"github.com/Regeneric/iot-drivers/libs/sx126x"
)

var staticConfig = hconfig.Config{
	Logging: hconfig.Logging{LogLevel: "DEBUG"},
	MQTT: hconfig.MQTT{
		Enable:            false,
		BrokerAddress:     "localhost",
		BrokerPort:        1883,
		Topic:             []string{"hws/sensors"},
		KeepAlive:         60,
		ReconnectInterval: 10,
		AutoReconnect:     true,
		DeviceName:        "teensy4_1",
		Username:          "-",
		Password:          "-",
	},
	SPI: hspi.Config{
		Enable: true,
		Devices: map[string]*hspi.Device{
			"spi1": {
				Enable:   true,
				Name:     "spi1",
				Speed:    2000000,
				Mode:     0,
				LSBFirst: false,
			},
		},
	},
	I2C: hi2c.Config{
		Enable: true,
		Devices: map[string]*hi2c.Device{
			"i2c0": {
				Enable: true,
				Name:   "i2c0",
				Speed:  400 * machine.KHz,
			},
			"i2c1": {
				Enable: false,
				Name:   "i2c1",
				Speed:  400 * machine.KHz,
				Pins: &hi2c.Pins{
					SCL: machine.GP27,
					SDA: machine.GP26,
				},
			},
		},
	},
	UART: hconfig.UART{
		Enable: false,
		Devices: map[string]hconfig.UARTDevice{
			"uart0": {
				Enable:     false,
				Name:       "0",
				Speed:      9600,
				DataLength: 8,
				Parity:     "N",
				StopBit:    1,
				DataFlow:   0,
			},
		},
	},
	OneWire: hconfig.OneWire{
		Enable: false,
		Devices: map[string]hconfig.OneWireDevice{
			"ow0": {
				Enable: false,
				Name:   "0",
			},
		},
	},
	SGP30: sgp30.Group{
		Enable: false,
		Devices: map[string]sgp30.Config{
			"sgp30_0": {
				Enable:               true,
				Name:                 "PRIMARY",
				BusName:              "i2c0",
				HumidityCompensation: false,
				UseDHT:               false,
				UseBME:               false,
				Address:              0x58,
				Location:             "INSIDE",
			},
		},
	},
	SX126X: sx126x.Config{
		Enable:          true,
		Modem:           "lora",
		Type:            "1262",
		Bandwidth:       500000,
		DC_DC:           false,
		Frequency:       433000000,
		PreambleLength:  12,
		PayloadLength:   32,
		TransmitPower:   12,
		StandbyMode:     "rc",
		SleepMode:       "warm_start",
		FrequencyRange:  []uint16{430, 440},
		RampTime:        800,
		DIO2AsRfSwitch:  true,
		RxQueueSize:     10,
		TxQueueSize:     10,
		RxBufferAddress: 128,
		TxBufferAddress: 0,
		TransmitTimeout: 0,
		TcxoVoltage:     0,
		TcxoTimeout:     0,
		LoRa: &sx126x.LoRa{
			SpreadingFactor: 9,
			CodingRate:      5,
			LDRO:            false,
			HeaderImplicit:  false,
			CRC:             true,
			InvertedIQ:      false,
			SyncWord:        0x1424,
			CAD: &sx126x.CAD{
				SymbolNumber:     2,
				DetectionPeak:    22,
				DetectionMinimum: 10,
				ExitMode:         1,
				Timeout:          0,
			},
		},
		FSK: &sx126x.FSK{
			Bitrate:                 4800,
			PulseShape:              0.5,
			FrequencyDeviation:      2400,
			PreambleDetectionLength: 32,
			SyncWordDetectionLength: 2,
			AddressComparison:       0,
			PacketType:              "variable",
			CRC:                     "2",
			Whitening:               true,
		},
		Pins: &sx126x.Pins{
			Reset: "15",
			Busy:  "2",
			DIO:   "20",
			CS:    "3",
		},
		Workarounds: &sx126x.Workarounds{
			Bandwidth500k:         true,
			TxClampConfig:         true,
			ImplicitHeaderTimeout: false,
			InvertedIQLoss:        false,
		},
	},
}

func GetStaticConfig() *hconfig.Config {
	return &staticConfig
}
