package hsgp30

import (
	"sync"
	"time"

	"github.com/Regeneric/iot-drivers/libs/sgp30"
)

type SGP struct {
	HW   *sgp30.Device
	MU   sync.Mutex
	ECO2 uint16
	TVOC uint16
	Err  error
}

// TODO add context
func (s *SGP) Run() {
	println("[ SGP ] func", "SGP.Run()", "params", "(-)", "return", "(-)", "lib", "hsgp30")

	if s.HW == nil {
		println("[ SGP ] No sensor found")
		return
	}

	measureTicker := time.NewTicker(1 * time.Second)
	defer measureTicker.Stop()

	calibTicker := time.NewTicker(1 * time.Hour)
	defer calibTicker.Stop()

	baseline := make([]uint8, 6)

	var buf = make([]uint8, 6)
	for range measureTicker.C {
		// TODO humidity compensation
		err := s.HW.MeasureIaq(buf)

		var eco2, tvoc uint16
		if err == nil {
			eco2 = uint16(buf[0])<<8 | uint16(buf[1])
			tvoc = uint16(buf[3])<<8 | uint16(buf[4])
		}

		s.MU.Lock()
		s.ECO2 = eco2
		s.TVOC = tvoc
		s.Err = err
		s.MU.Unlock()
	}

	for range calibTicker.C {
		if err := s.HW.GetIaqBaseline(baseline); err != nil {
			println("[ SGP ] Get baseline error")
			continue
		}

		// TODO save to persistentn memory
	}
}

func (s *SGP) Read() (uint16, uint16, error) {
	s.MU.Lock()
	defer s.MU.Unlock()

	return s.ECO2, s.TVOC, s.Err
}
