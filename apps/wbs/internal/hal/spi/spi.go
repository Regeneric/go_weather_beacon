package hspi

import (
	"errors"
	"machine"
)

type Config struct {
	Enable  bool
	Devices map[string]*Device
}

type Device struct {
	Enable   bool
	Name     string
	Speed    uint32
	Mode     uint8
	LSBFirst bool
	Pins     *Pins
	bus      *machine.SPI
}

type Pins struct {
	MISO machine.Pin
	MOSI machine.Pin
	SCK  machine.Pin
	CS   machine.Pin
}

func (d *Device) Tx(w, r []uint8) error { return d.bus.Tx(w, r) }
func (d *Device) String() string        { return d.Name }
func (d *Device) IsNil() bool           { return d == nil }
func (d *Device) Close() {
	d.bus = nil
	d.Pins = &Pins{
		MOSI: machine.NoPin,
		MISO: machine.NoPin,
		SCK:  machine.NoPin,
		CS:   machine.NoPin,
	}
}

func New(device *Device) (*Device, error) {
	if device == nil {
		return nil, errors.New("Bus state improper; device is nil")
	}

	var bus *machine.SPI
	var miso, mosi, sck machine.Pin

	if device.Pins != nil {
		miso = device.Pins.MISO
		mosi = device.Pins.MOSI
		sck = device.Pins.SCK
	}

	switch device.Name {
	case "spi0":
		bus = machine.SPI0
		if device.Pins == nil {
			miso = machine.SPI0_SDI_PIN
			mosi = machine.SPI0_SDO_PIN
			sck = machine.SPI0_SCK_PIN
		}
	case "spi1":
		bus = machine.SPI1
		if device.Pins == nil {
			miso = machine.SPI1_SDI_PIN
			mosi = machine.SPI1_SDO_PIN
			sck = machine.SPI1_SCK_PIN
		}
	default:
		return nil, errors.New("Unknown SPI bus")
	}

	err := bus.Configure(
		machine.SPIConfig{
			Frequency: device.Speed,
			SDI:       miso,
			SDO:       mosi,
			SCK:       sck,
			LSBFirst:  device.LSBFirst,
			Mode:      device.Mode,
		})

	if err != nil {
		return nil, errors.New("Could not configure SPI bus")
	}

	device.bus = bus
	return device, nil
}

func Setup(config *Config) (map[string]*Device, func(), error) {
	if config == nil {
		return nil, nil, errors.New("Bus state improper; config is nil")
	}

	if config.Enable == false {
		return nil, func() {}, errors.New("Bus disabled in the config")
	}

	connections := make(map[string]*Device)
	var closers []func()

	cleanup := func() {
		for _, close := range closers {
			close()
		}
	}

	for key, device := range config.Devices {
		if device.Enable == false {
			continue
		}

		bus, err := New(device)
		if err != nil {
			cleanup()
			return nil, func() {}, err
		}
		closers = append(closers, bus.Close)

		connections[key] = bus
	}

	return connections, cleanup, nil
}

// package hspi

// import (
// 	"errors"
// 	"machine"
// 	hconfig "wbs/internal/config"
// 	"wbs/internal/hlog"
// )

// type SPIAdapter struct {
// 	bus  *machine.SPI
// 	name string
// }

// func New(device string, speed uint32, mode uint8, lsbFirst bool) (*SPIAdapter, error) {
// 	log := hlog.SerialLog{LogLevel: hlog.DEBUG}

// 	log.Debug("[ SPI ] func", "New()", "params", "(string, uint32)", "return", "(*SPIAdapter, error)", "package", "hspi")
// 	log.Info("[ SPI ] Initializing SPI bus;", "bus", device)

// 	var bus *machine.SPI
// 	var mosi, miso, sck machine.Pin

// 	switch device {
// 	case "spi0":
// 		bus = machine.SPI0
// 		mosi = machine.SPI0_SDO_PIN
// 		miso = machine.SPI0_SDI_PIN
// 		sck = machine.SPI0_SCK_PIN
// 	case "spi1":
// 		bus = machine.SPI1
// 		mosi = machine.SPI1_SDO_PIN
// 		miso = machine.SPI1_SDI_PIN
// 		sck = machine.SPI1_SCK_PIN
// 	default:
// 		return nil, errors.New("[ SPI ] Unknown SPI bus '" + device + "'")
// 	}

// 	err := bus.Configure(
// 		machine.SPIConfig{
// 			Frequency: speed,
// 			SDI:       miso,
// 			SDO:       mosi,
// 			SCK:       sck,
// 			LSBFirst:  lsbFirst,
// 			Mode:      mode,
// 		})
// 	if err != nil {
// 		return nil, errors.New("[ SPI ] Could not configure SPI bus '" + device + "'")
// 	}

// 	return &SPIAdapter{
// 		bus:  bus,
// 		name: device,
// 	}, nil
// }

// func Setup(cfg *hconfig.SPI) (map[string]*SPIAdapter, func(), error) {
// 	log := hlog.SerialLog{LogLevel: hlog.DEBUG}

// 	log.Debug("[ SPI ] func", "Setup()", "params", "(*hconfig.SPI)", "return", "(map[string]*SPIAdapter, func(), error)", "package", "hspi")
// 	log.Info("[ SPI ] Bus setup")

// 	if cfg == nil {
// 		return nil, func() {}, errors.New("[ SPI ] Bus state improper; cfg is nil")
// 	}

// 	if cfg.Enable == false {
// 		return nil, func() {}, errors.New("[ SPI ] Bus disabled in the config file")
// 	}

// 	conns := make(map[string]*SPIAdapter)
// 	var closers []func() error

// 	cleanup := func() {
// 		for i, c := range closers {
// 			log.Debug("[ SPI ] Closing SPI bus connection...", "connection", i)
// 			_ = c()
// 		}
// 	}

// 	for key, dev := range cfg.Devices {
// 		if dev.Enable == false {
// 			log.Info("[ SPI ] Bus disabled", "bus", key)
// 			continue
// 		}

// 		bus, err := New(key, uint32(dev.Speed), dev.Mode, false)
// 		if err != nil {
// 			cleanup()
// 			return nil, func() {}, errors.New("[ SPI ] Failed to init SPI [" + key + "] (" + dev.Name + "): " + err.Error())
// 		}
// 		closers = append(closers, bus.Close)

// 		conns[key] = bus
// 		log.Info("[ SPI ] Bus configured;", "bus", key, "name", dev.Name, "speed", dev.Speed)
// 	}

// 	return conns, cleanup, nil
// }

// func (d *SPIAdapter) Tx(w, r []uint8) error { return d.bus.Tx(w, r) }
// func (d *SPIAdapter) String() string        { return d.name }
// func (d *SPIAdapter) Close() error          { return nil }
