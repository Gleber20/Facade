package main

import "fmt"

//type CPU struct{}
//
//func (CPU) Start() { fmt.Println("CPU started") }
//
//type Memory struct{}
//
//func (Memory) Load() { fmt.Println("Memory loaded") }
//
//type Computer struct {
//	cpu CPU
//	mem Memory
//}
//
//func (c Computer) Run() {
//	c.cpu.Start()
//	c.mem.Load()
//	fmt.Println("Computer is running")
//}
//func main() {
//	pc := Computer{}
//	pc.Run()
//}

type FuelSystem struct{}

func (f *FuelSystem) Fill() {
	fmt.Println("Заправка топливных баков завершена.")
}

type EngineSystem struct{}

func (e *EngineSystem) Ignite() {
	fmt.Println("Двигатели запущены.")
}

type NavigationSystem struct{}

func (n *NavigationSystem) Calibrate() {
	fmt.Println("Навигационная система откалибрована.")
}

type CommunicationSystem struct{}

func (c *CommunicationSystem) Connect() {
	fmt.Println("Связь с центром управления установлена.")
}

type SecuritySystem struct{}

func (s *SecuritySystem) Check() {
	fmt.Println("Все системы безопасности в норме.")
}

type LaunchFacade struct {
	fuel     *FuelSystem
	engine   *EngineSystem
	nav      *NavigationSystem
	comms    *CommunicationSystem
	security *SecuritySystem
}

func NewLaunchFacade() *LaunchFacade {
	return &LaunchFacade{
		fuel:     &FuelSystem{},
		engine:   &EngineSystem{},
		nav:      &NavigationSystem{},
		comms:    &CommunicationSystem{},
		security: &SecuritySystem{},
	}
}

func (l *LaunchFacade) StartLaunchSequence() {
	fmt.Println("Подготовка к запуску началась...")
	l.security.Check()
	l.fuel.Fill()
	l.nav.Calibrate()
	l.comms.Connect()
	l.engine.Ignite()
	fmt.Println("Корабль успешно запущен!")
}

func main() {
	facade := NewLaunchFacade()
	facade.StartLaunchSequence()
}
