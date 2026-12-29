package telemetry

import (
	"testing"
)

func TestPomodoroTransitions(t *testing.T) {
	svc := New(nil, 25, 5)
	var last Snapshot
	svc.Subscribe(func(s Snapshot) { last = s })

	svc.RefreshNow()
	if last.Pomodoro.Phase != "work" || last.Pomodoro.Running || last.Pomodoro.RemainingSec != 1500 {
		t.Fatalf("unexpected initial pomodoro: %+v", last.Pomodoro)
	}

	svc.HandlePomodoro("toggle")
	if !last.Pomodoro.Running {
		t.Fatal("expected pomodoro to be running after toggle")
	}

	svc.HandlePomodoro("skip")
	if last.Pomodoro.Phase != "break" || last.Pomodoro.Running || last.Pomodoro.RemainingSec != 300 {
		t.Fatalf("unexpected pomodoro after skip: %+v", last.Pomodoro)
	}

	svc.HandlePomodoro("reset")
	if last.Pomodoro.RemainingSec != 300 || last.Pomodoro.Running {
		t.Fatalf("unexpected pomodoro after reset: %+v", last.Pomodoro)
	}
}

func TestWeatherWMOMapping(t *testing.T) {
	icon, vi, en := describeWMO(0)
	if icon != "sun" || vi == "" || en != "Clear" {
		t.Fatalf("unexpected WMO 0: %s %s %s", icon, vi, en)
	}
	icon2, _, _ := describeWMO(95)
	if icon2 != "storm" {
		t.Fatalf("expected storm for WMO 95, got %s", icon2)
	}
}
