package hi2c

import (
	"errors"
	"machine"
)

type Config struct {
	Enable  bool
	Devices map[string]*Device
}

type Device struct {
	Enable bool
	Name   string
	Speed  uint32
	Pins   *Pins
	bus    *machine.I2C
}

type Pins struct {
	SCL machine.Pin
	SDA machine.Pin
}

func (d *Device) Tx(addr uint16, w, r []uint8) error { return d.bus.Tx(addr, w, r) }
func (d *Device) String() string                     { return d.Name }
func (d *Device) IsNil() bool                        { return d == nil }
func (d *Device) Close()                             { d.bus = nil; d.Pins.SCL = machine.NoPin; d.Pins.SDA = machine.NoPin }

func New(device *Device) (*Device, error) {
	var bus *machine.I2C
	var scl, sda machine.Pin

	if device.Pins != nil {
		scl = device.Pins.SCL
		sda = device.Pins.SDA
	}

	switch device.Name {
	case "i2c0":
		bus = machine.I2C0
		if device.Pins == nil {
			scl = machine.I2C0_SCL_PIN
			sda = machine.I2C0_SDA_PIN
		}
	case "i2c1":
		bus = machine.I2C1
		if device.Pins == nil {
			scl = machine.I2C1_SCL_PIN
			sda = machine.I2C1_SDA_PIN
		}
	default:
		return nil, errors.New("Unknown I2C bus")
	}

	err := bus.Configure(machine.I2CConfig{
		Frequency: device.Speed,
		SDA:       sda,
		SCL:       scl,
	})

	if err != nil {
		return nil, errors.New("Could not configure I2C bus")
	}

	device.bus = bus
	return device, nil
}

func Setup(config *Config) (map[string]*Device, func(), error) {
	if config == nil {
		return nil, func() {}, errors.New("Bus state improper; config is nil")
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

// package hi2c

// import (
// 	"errors"
// 	"machine"
// 	"time"
// 	hconfig "wbs/internal/config"
// )

// type I2CAdapter struct {
// 	bus  *machine.I2C
// 	name string
// }

// func New(device string, speed uint32) (*I2CAdapter, error) {
// 	println("[ I2C ] func", "New()", "params", "(string, uint32)", "return", "(*I2CAdapter, error)", "package", "hi2c")
// 	println("[ I2C ] Initializing I2C bus;", "bus [", device, "]")

// 	var bus *machine.I2C
// 	var sda, scl machine.Pin

// 	switch device {
// 	case "i2c0":
// 		// bus = machine.I2C1
// 		// sda = machine.I2C1_SDA_PIN
// 		// scl = machine.I2C1_SCL_PIN
// 		bus = machine.I2C0
// 		sda = machine.I2C0_SDA_PIN
// 		scl = machine.I2C0_SCL_PIN
// 	case "i2c1":
// 		// bus = machine.I2C2
// 		// sda = machine.I2C2_SDA_PIN
// 		// scl = machine.I2C2_SCL_PIN
// 		bus = machine.I2C1
// 		sda = machine.I2C1_SDA_PIN
// 		scl = machine.I2C1_SCL_PIN
// 	// case "i2c2":
// 	// 	bus = machine.I2C3
// 	// 	sda = machine.I2C3_SDA_PIN
// 	// 	scl = machine.I2C3_SCL_PIN
// 	default:
// 		return nil, errors.New("[ I2C ] Unknown I2C bus '" + device + "'")
// 	}

// 	if err := bus.Configure(machine.I2CConfig{Frequency: speed, SDA: sda, SCL: scl}); err != nil {
// 		return nil, errors.New("[ I2C ] Could not configure I2C bus '" + device + "'")
// 	}

// 	return &I2CAdapter{
// 		bus:  bus,
// 		name: device,
// 	}, nil
// }

// func Setup(cfg *hconfig.I2C) (map[string]*I2CAdapter, func(), error) {
// 	println("[ I2C ] func", "Setup()", "params", "(*hconfig.I2C)", "return", "(map[string]*I2CAdapter, func(), error)", "package", "hi2c")
// 	println("[ I2C ] I2C bus setup")

// 	if cfg == nil {
// 		return nil, func() {}, errors.New("[ I2C ] I2C bus state improper; cfg is nil")
// 	}

// 	if cfg.Enable == false {
// 		return nil, func() {}, errors.New("[ I2C ] I2C bus disabled in the config file")
// 	}

// 	conns := make(map[string]*I2CAdapter)
// 	var closers []func() error

// 	cleanup := func() {
// 		for i, c := range closers {
// 			println("[ I2C ] Closing I2C bus connection...", "connection [", i, "]")
// 			_ = c()
// 		}
// 	}

// 	for key, dev := range cfg.Devices {
// 		if dev.Enable == false {
// 			println("[ I2C ] I2C bus disabled", "bus", key)
// 			continue
// 		}

// 		bus, err := New(key, dev.Speed)
// 		if err != nil {
// 			cleanup()
// 			return nil, func() {}, errors.New("[ I2C ] Failed to init I2C [" + key + "] (" + dev.Name + "): " + err.Error())
// 		}
// 		closers = append(closers, bus.Close)

// 		conns[key] = bus
// 		println("[ I2C ] Bus configured;", "bus [", key, "] name [", dev.Name, "] speed [", dev.Speed, "]")
// 	}

// 	return conns, cleanup, nil
// }

// // TODO mutex implementation
// func (d *I2CAdapter) Tx(addr uint16, w, r []uint8) error { return d.bus.Tx(addr, w, r) }
// func (d *I2CAdapter) String() string                     { return d.name }
// func (d *I2CAdapter) Close() error                       { return nil }
// func (d *I2CAdapter) IsNil() bool                        { return d == nil }

// func (d *I2CAdapter) WaitReady(addr uint16, timeout time.Duration) error {
// 	deadline := time.Now().Add(timeout)

// 	var err error
// 	for time.Now().Before(deadline) {
// 		err = d.bus.Tx(addr, nil, nil)
// 		if err == nil {
// 			return nil
// 		}
// 		time.Sleep(250 * time.Microsecond)
// 	}

// 	return errors.New("[ I2C ] ACK polling timeout: " + err.Error())
// }
