package weather

import (
	"sync"
	"time"
)

// Snapshot is one consistent read of what the dashboard shows. The UI copies
// one per frame; the worker replaces fields under the service lock.
type Snapshot struct {
	Hour, Min, Sec int16
	Day            int16
	Month          string
	Weekday        string
	Year           int16
	NowUnix        int64

	NTPSynced bool
	NTPBusy   bool

	TempTenths int16
	Summary    string
	WindKPH    int16
	WindDir    string
	WeatherAt  int64
	Busy       bool
	Refreshes  int
}

type sample struct {
	temp    int16
	summary string
	wind    int16
	dir     string
}

// The fake forecast cycles through these samples on every fetch. Quebec City
// in early December makes the numbers plausible.
var samples = [...]sample{
	{42, "Partly cloudy", 12, "NW"},
	{38, "Light rain", 18, "W"},
	{29, "Snow", 22, "NE"},
	{47, "Clear", 8, "SW"},
}

var weekdays = [...]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
var months = [...]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

// Service simulates the network side of the app: a wall clock kept by an NTP
// sync, and a weather fetch with visible latency. The UI only ever calls
// Snapshot (a short lock) and Refresh (a non-blocking channel send), so a
// slow "network" never blocks a frame.
type Service struct {
	mu      sync.Mutex
	snap    Snapshot
	wall    time.Time
	step    int
	refresh chan struct{}
}

// NewService builds the service in its initial state, without starting any
// goroutines. Call Start from the firmware when the UI is ready.
func NewService() *Service {
	s := &Service{
		wall:    time.Date(2026, 12, 3, 9, 41, 0, 0, time.UTC),
		refresh: make(chan struct{}, 1),
	}
	w := samples[0]
	s.mu.Lock()
	s.snap = Snapshot{
		NTPSynced:  true,
		TempTenths: w.temp,
		Summary:    w.summary,
		WindKPH:    w.wind,
		WindDir:    w.dir,
		WeatherAt:  s.wall.Unix(),
	}
	s.publishLocked()
	s.mu.Unlock()
	return s
}

// Start launches the three workers. They only touch the service, never the
// canvas, so the UI goroutine stays the sole owner of the display.
func (s *Service) Start() {
	go s.clockLoop()
	go s.ntpLoop()
	go s.weatherLoop()
}

// Snapshot is the only read the UI needs. The lock is held just long enough
// to copy the struct.
func (s *Service) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snap
}

// Refresh asks the weather worker to fetch again. It marks the UI busy
// immediately and never waits for the worker, so a tap returns at once.
func (s *Service) Refresh() {
	s.mu.Lock()
	s.snap.Busy = true
	s.mu.Unlock()
	select {
	case s.refresh <- struct{}{}:
	default: // a refresh is already queued
	}
}

// clockLoop advances the simulated wall clock once a second.
func (s *Service) clockLoop() {
	for {
		time.Sleep(time.Second)
		s.mu.Lock()
		s.wall = s.wall.Add(time.Second)
		s.publishLocked()
		s.mu.Unlock()
	}
}

// ntpLoop resyncs every 20 seconds. The short "syncing" window is simulated
// latency; the clock loop keeps running while it is up.
func (s *Service) ntpLoop() {
	for {
		time.Sleep(20 * time.Second)
		s.setNTP(false, true)
		time.Sleep(900 * time.Millisecond)
		s.setNTP(true, false)
	}
}

// weatherLoop is the fake Internet fetch. The 1.4 second sleep stands in for
// the request; the UI keeps drawing clock ticks and handling taps meanwhile.
//
//doc:begin weather-worker
func (s *Service) weatherLoop() {
	for {
		s.fetchWeather()
		// Wait for an explicit Refresh or the periodic poll.
		select {
		case <-s.refresh:
		case <-time.After(15 * time.Second):
		}
	}
}

//doc:end weather-worker

func (s *Service) fetchWeather() {
	s.mu.Lock()
	s.snap.Busy = true
	s.mu.Unlock()

	time.Sleep(1400 * time.Millisecond) // pretend the request is in flight

	s.mu.Lock()
	s.step = (s.step + 1) % len(samples)
	w := samples[s.step]
	s.snap.Busy = false
	s.snap.TempTenths = w.temp
	s.snap.Summary = w.summary
	s.snap.WindKPH = w.wind
	s.snap.WindDir = w.dir
	s.snap.WeatherAt = s.wall.Unix()
	s.snap.Refreshes++
	s.mu.Unlock()
}

func (s *Service) setNTP(synced, busy bool) {
	s.mu.Lock()
	s.snap.NTPSynced = synced
	s.snap.NTPBusy = busy
	s.mu.Unlock()
}

// publishLocked refreshes the clock fields and the age the UI shows. The
// caller holds s.mu.
func (s *Service) publishLocked() {
	s.snap.Hour = int16(s.wall.Hour())
	s.snap.Min = int16(s.wall.Minute())
	s.snap.Sec = int16(s.wall.Second())
	s.snap.Day = int16(s.wall.Day())
	s.snap.Year = int16(s.wall.Year())
	s.snap.Month = months[int(s.wall.Month())-1]
	s.snap.Weekday = weekdays[int(s.wall.Weekday())]
	s.snap.NowUnix = s.wall.Unix()
}
