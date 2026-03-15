package lora

import (
	"errors"
	"machine"
	"reflect"
	"strconv"
	"time"
	"wbs/internal/hlog"

	"github.com/Regeneric/iot-drivers/libs/sx126x"
)

type Node struct {
	hw  Transceiver
	cfg *sx126x.Config
}

func New(modem Transceiver, cfg *sx126x.Config) (*Node, error) {
	if cfg == nil {
		return nil, errors.New("LoRa modem state improper; cfg is nil")
	}
	if modem == nil || reflect.ValueOf(modem).IsNil() {
		return nil, errors.New("LoRa modem state improper; modem is nil")
	}

	if cfg.Enable == false {
		return nil, errors.New("LoRa modem disabled in the config")
	}

	return &Node{
		hw:  modem,
		cfg: cfg,
	}, nil
}

func Setup(n *Node) error {
	if n == nil {
		return errors.New("LoRa modem state improper; node is nil")
	}
	if n.cfg == nil {
		return errors.New("LoRa modem state improper; cfg is nil")
	}
	if n.hw == nil || reflect.ValueOf(n.hw).IsNil() {
		return errors.New("LoRa modem state improper; cfg is nil")
	}

	if n.cfg.Enable == false {
		return errors.New("LoRa modem disabled in the config")
	}

	log := hlog.SerialLog{LogLevel: hlog.DEBUG}

	// ************************************************************************
	// = 14.3 Circuit Configuration for Basic Rx Operation ===
	// ------------------------------------------------------------------------
	if err := n.hw.HardReset(); err != nil {
		return err
	}

	// = 13.6.2 ClearDeviceErrors ========
	if err := n.hw.ClearDeviceErrors(true); err != nil {
		log.Error("[ LoRa ] Could not clear device errors", "error", err)
	}
	// ---------------------------------

	// = 13.1.11 SetRegulatorMode ======
	if err := n.hw.SetStandby(sx126x.StandbyRc); err != nil {
		return err
	}

	regulator := sx126x.RegulatorLdo
	if n.cfg.DC_DC == true {
		regulator = sx126x.RegulatorDcDc
	}

	if err := n.hw.SetRegulatorMode(regulator); err != nil {
		return err
	}
	// ---------------------------------

	// = 13.1.2 SetStandby =============
	stringToStandby := map[string]sx126x.StandbyMode{
		"rc":   sx126x.StandbyRc,
		"xosc": sx126x.StandbyXosc,
	}

	standby, ok := stringToStandby[n.cfg.StandbyMode]
	if !ok {
		standby = sx126x.StandbyRc
		log.Warn("[ LoRa ] Unknown standby mode", "mode", n.cfg.StandbyMode)
		log.Warn("[ LoRa ] Limiting standby mode to RC")
	}

	if err := n.hw.SetStandby(standby); err != nil {
		return err
	}
	// ---------------------------------

	// = 13.4.2 SetPacketType ==========
	stringToPacket := map[string]sx126x.PacketType{
		"lora": sx126x.PacketTypeLoRa,
		"fsk":  sx126x.PacketTypeGFSK,
	}

	packet, ok := stringToPacket[n.cfg.Modem]
	if !ok {
		packet = sx126x.PacketTypeLoRa
		log.Warn("[ LoRa ] Unknown packet type", "packet", n.cfg.Modem)
		log.Warn("[ LoRa ] Limiting pakcet type to LoRa")
	}

	if err := n.hw.SetPacketType(packet); err != nil {
		return err
	}
	// ---------------------------------

	// = 13.1.13 CalibrateImage ========
	wordToFreq := map[uint16]sx126x.CalibrationImageFreq{
		430: sx126x.CalImg430,
		440: sx126x.CalImg440,
		470: sx126x.CalImg470,
		510: sx126x.CalImg510,
		779: sx126x.CalImg779,
		787: sx126x.CalImg787,
		863: sx126x.CalImg863,
		870: sx126x.CalImg870,
		902: sx126x.CalImg902,
		928: sx126x.CalImg928,
	}

	freq1, freq1Ok := wordToFreq[n.cfg.FrequencyRange[0]]
	freq2, freq2Ok := wordToFreq[n.cfg.FrequencyRange[1]]

	if !freq1Ok || !freq2Ok {
		freq1 = sx126x.CalImg430
		freq2 = sx126x.CalImg440

		log.Warn("[ LoRa ] Unknown frequency", "freq1", n.cfg.FrequencyRange[0], "freq2", n.cfg.FrequencyRange[1])
		log.Warn("[ LoRa ] Limiting frequency range to 430-440")
	}

	if err := n.hw.CalibrateImage(freq1, freq2); err != nil {
		return err
	}
	// ---------------------------------

	// = 13.4.1 SetRfFrequency =========
	if err := n.hw.SetRfFrequency(sx126x.Frequency(n.cfg.Frequency)); err != nil {
		return err
	}
	// ---------------------------------

	// = 13.1.14 SetPaConfig ===========
	if err := n.hw.SetPaConfig(); err != nil {
		return err
	}
	// ---------------------------------

	// = 13.4.4 SetTxParams ============
	wordToRamp := map[uint16]sx126x.RampTime{
		10:   sx126x.PaRamp10u,
		20:   sx126x.PaRamp20u,
		40:   sx126x.PaRamp40u,
		80:   sx126x.PaRamp80u,
		200:  sx126x.PaRamp200u,
		800:  sx126x.PaRamp800u,
		1700: sx126x.PaRamp1700u,
		3400: sx126x.PaRamp3400u,
	}

	ramp, ok := wordToRamp[n.cfg.RampTime]
	if !ok {
		ramp = sx126x.PaRamp800u
		log.Warn("[ LoRa ] Unknown ramp time value", "rampTime", n.cfg.RampTime)
		log.Warn("[ LoRa ] Limiting ramp time to 800us")
	}

	if err := n.hw.SetTxParams(n.cfg.TransmitPower, ramp); err != nil {
		return err
	}
	// ---------------------------------

	// = 13.4.8 SetBufferBaseAddress ===
	if err := n.hw.SetBufferBaseAddress(n.cfg.TxBufferAddress, n.cfg.RxBufferAddress); err != nil {
		return err
	}
	// ---------------------------------

	// = 13.4.5 SetModulationParams ====
	if err := n.hw.SetModulationParams(n.hw.ModulationConfigLoRa(n.cfg.LoRa.SpreadingFactor, n.cfg.LoRa.CodingRate, sx126x.Frequency(n.cfg.Bandwidth), n.cfg.LoRa.LDRO)); err != nil {
		return err
	}
	// ---------------------------------

	// = 13.4.6 SetPacketParams ========
	header := sx126x.HeaderExplicit
	if n.cfg.LoRa.HeaderImplicit == true {
		header = sx126x.HeaderImplicit
	}

	crc := sx126x.CrcOff
	if n.cfg.LoRa.CRC == true {
		crc = sx126x.CrcOn
	}

	iq := sx126x.IqStandard
	if n.cfg.LoRa.InvertedIQ == true {
		iq = sx126x.IqInverted
	}

	if err := n.hw.SetPacketParams(n.hw.PacketLoRaConfig(n.cfg.PreambleLength, header, int(n.cfg.PayloadLength), crc, iq)); err != nil {
		return err
	}
	// ---------------------------------

	// = 13.3.1 SetDioIrqParams ========
	mask := sx126x.IrqTxDone | sx126x.IrqRxDone | sx126x.IrqTimeout | sx126x.IrqCrcErr | sx126x.IrqHeaderErr // Default mask, can be changed later
	if err := n.hw.SetDioIrqParams(mask); err != nil {
		return err
	}
	// ---------------------------------

	// = LoRa SyncWord =================
	if _, err := n.hw.WriteRegister(uint16(sx126x.RegLoraSyncWordMsb), []uint8{uint8(n.cfg.LoRa.SyncWord >> 8), uint8(n.cfg.LoRa.SyncWord)}); err != nil {
		return err
	}

	syncWord := make([]uint8, 2)
	if _, err := n.hw.ReadRegister(uint16(sx126x.RegLoraSyncWordMsb), syncWord); err != nil {
		return err
	} else {
		sw := uint16(syncWord[0])<<8 | uint16(syncWord[1])
		log.Info("[ LoRa ] Read register success", "syncWord", sx126x.Hex16(sw))
	}
	// ---------------------------------

	// = 13.3.5 SetDIO2AsRfSwitchCtrl ==
	if err := n.hw.SetDIO2AsRfSwitchCtrl(n.cfg.DIO2AsRfSwitch); err != nil {
		return err
	}
	// ---------------------------------

	// = 13.1.5 SetRx ==================
	if err := n.hw.SetRx(int32(sx126x.RxContinuous)); err != nil {
		return err
	}
	// ---------------------------------

	// ------------------------------------------------------------------------
	return nil
}

func (n *Node) Close() error {
	log := hlog.SerialLog{LogLevel: hlog.DEBUG}

	stringToSleep := map[string]sx126x.SleepConfig{
		"cold_start":     sx126x.SleepColdStart,
		"warm_start":     sx126x.SleepWarmStart,
		"cold_start_rtc": sx126x.SleepColdStartRtc,
		"warm_start_rtc": sx126x.SleepWarmStartRtc,
	}

	mode, ok := stringToSleep[n.cfg.SleepMode]
	if !ok {
		mode = sx126x.SleepWarmStart
		log.Warn("[ LoRa ] Unknown sleep mode", "mode", n.cfg.SleepMode)
		log.Warn("[ LoRa ] Limiting sleep mode to Warm Start")
	}

	if err := n.hw.Close(mode); err != nil {
		return errors.New("[ LoRa ] Critical failure during SX126X modem shutdown: " + err.Error())
	}

	return nil
}

// Translate from periph.io to generic interfaces
type Pin struct {
	pin  machine.Pin
	edge chan struct{}
}

func (p *Pin) In(pull sx126x.Pull, edge sx126x.Edge) error {
	mp := map[sx126x.Pull]machine.PinMode{
		sx126x.Float:    machine.PinInput,
		sx126x.PullDown: machine.PinInputPulldown,
		sx126x.PullUp:   machine.PinInputPullup,
	}

	// No change means no change
	if pull != sx126x.PullNoChange {
		p.pin.Configure(
			machine.PinConfig{
				Mode: mp[pull],
			},
		)
	}

	me := map[sx126x.Edge]machine.PinChange{
		sx126x.NoEdge:      0,
		sx126x.RisingEdge:  machine.PinRising,
		sx126x.FallingEdge: machine.PinFalling,
		sx126x.BothEdges:   machine.PinToggle,
	}

	if edge == sx126x.NoEdge {
		// Disable interrupts - no callback
		return p.pin.SetInterrupt(me[edge], nil)
	}

	// ISR sets up a flag so we can handle it later in i.e. WaitForEdge
	return p.pin.SetInterrupt(me[edge], func(machine.Pin) {
		// If the channel is full, ISR will not block; it'll just drop this event and move on
		select {
		case p.edge <- struct{}{}:
		default:
		}
	})
}

func (p *Pin) Out(l sx126x.Level) error {
	p.pin.Configure(machine.PinConfig{Mode: machine.PinOutput}) // It's redundant if pin was configured as PinOutput somwhere else
	p.pin.Set(bool(l))
	return nil
}

func (p *Pin) Read() sx126x.Level {
	return sx126x.Level(p.pin.Get())
}

func (p *Pin) WaitForEdge(timeout time.Duration) bool {
	timeoutChannel := time.After(timeout)
	for {
		// Either one of these events will happen eventually
		select {
		case <-timeoutChannel:
			return false
		case <-p.edge:
			return true
		}
	}
}

type PinReg struct{}

func (p PinReg) ByName(name string) sx126x.PinIO {
	namedPin, err := strconv.Atoi(name)
	if err != nil {
		return nil
	}

	pin := machine.Pin(namedPin)
	return &Pin{pin: pin, edge: make(chan struct{}, 1)}
}
