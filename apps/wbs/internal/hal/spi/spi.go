package hspi

import (
	"errors"
	"machine"
	hconfig "wbs/internal/config"
	"wbs/internal/hlog"
)

type SPIAdapter struct {
	bus  *machine.SPI
	name string
}

func New(device string, speed uint32, mode uint8, lsbFirst bool) (*SPIAdapter, error) {
	log := hlog.SerialLog{LogLevel: hlog.DEBUG}

	log.Debug("[ SPI ] func", "New()", "params", "(string, uint32)", "return", "(*SPIAdapter, error)", "package", "hspi")
	log.Info("[ SPI ] Initializing SPI bus;", "bus", device)

	var bus *machine.SPI
	var mosi, miso, sck machine.Pin

	switch device {
	case "spi0":
		bus = machine.SPI0
		mosi = machine.SPI0_SDO_PIN
		miso = machine.SPI0_SDI_PIN
		sck = machine.SPI0_SCK_PIN
	case "spi1":
		bus = machine.SPI1
		mosi = machine.SPI1_SDO_PIN
		miso = machine.SPI1_SDI_PIN
		sck = machine.SPI1_SCK_PIN
	default:
		return nil, errors.New("[ SPI ] Unknown SPI bus '" + device + "'")
	}

	err := bus.Configure(
		machine.SPIConfig{
			Frequency: speed,
			SDI:       miso,
			SDO:       mosi,
			SCK:       sck,
			LSBFirst:  lsbFirst,
			Mode:      mode,
		})
	if err != nil {
		return nil, errors.New("[ SPI ] Could not configure SPI bus '" + device + "'")
	}

	return &SPIAdapter{
		bus:  bus,
		name: device,
	}, nil
}

func Setup(cfg *hconfig.SPI) (map[string]*SPIAdapter, func(), error) {
	log := hlog.SerialLog{LogLevel: hlog.DEBUG}

	log.Debug("[ SPI ] func", "Setup()", "params", "(*hconfig.SPI)", "return", "(map[string]*SPIAdapter, func(), error)", "package", "hspi")
	log.Info("[ SPI ] Bus setup")

	if cfg == nil {
		return nil, func() {}, errors.New("[ SPI ] Bus state improper; cfg is nil")
	}

	if cfg.Enable == false {
		return nil, func() {}, errors.New("[ SPI ] Bus disabled in the config file")
	}

	conns := make(map[string]*SPIAdapter)
	var closers []func() error

	cleanup := func() {
		for i, c := range closers {
			log.Debug("[ SPI ] Closing SPI bus connection...", "connection", i)
			_ = c()
		}
	}

	for key, dev := range cfg.Devices {
		if dev.Enable == false {
			log.Info("[ SPI ] Bus disabled", "bus", key)
			continue
		}

		bus, err := New(key, uint32(dev.Speed), dev.Mode, false)
		if err != nil {
			cleanup()
			return nil, func() {}, errors.New("[ SPI ] Failed to init SPI [" + key + "] (" + dev.Name + "): " + err.Error())
		}
		closers = append(closers, bus.Close)

		conns[key] = bus
		log.Info("[ SPI ] Bus configured;", "bus", key, "name", dev.Name, "speed", dev.Speed)
	}

	return conns, cleanup, nil
}

func (d *SPIAdapter) Tx(w, r []uint8) error { return d.bus.Tx(w, r) }
func (d *SPIAdapter) String() string        { return d.name }
func (d *SPIAdapter) Close() error          { return nil }
