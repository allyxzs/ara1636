package main

import (
	"fmt"
	"math"
)

type Input struct {
	Magnitude float64 `json:"magnitude"`
	DepthKm float64 `json:"depth_km"`
	DistanceKm float64 `json:"distance_km"`
	SilicaPct float64 `json:"silica_pct"`
}
type Result struct {
	ShakingIndex float64 `json:"shaking_index"`
	PWaveTimeS float64 `json:"p_wave_time_s"`
	SWaveTimeS float64 `json:"s_wave_time_s"`
	SMinusPS float64 `json:"s_minus_p_s"`
	ExplosivityIndex float64 `json:"explosivity_index"`
}

func round4(x float64) float64 { return math.Round(x*10000) / 10000 }

func compute(in Input) (Result, error) {
	magnitude := in.Magnitude
	depth_km := in.DepthKm
	distance_km := in.DistanceKm
	silica_pct := in.SilicaPct
	if magnitude < 0 || magnitude > 10 || depth_km < 0 || depth_km > 700 || distance_km < 1 || distance_km > 20000 || silica_pct < 35 || silica_pct > 80 {
		return Result{}, fmt.Errorf("input out of range")
	}
	shaking_index := (magnitude * 20.0 - depth_km * 0.15 - distance_km * 0.05)
	p_wave_time_s := (distance_km / 6.0)
	s_wave_time_s := (distance_km / 3.5)
	s_minus_p_s := (distance_km / 3.5 - distance_km / 6.0)
	explosivity_index := (silica_pct * 0.8 + magnitude * 4.0)
	return Result{round4(shaking_index), round4(p_wave_time_s), round4(s_wave_time_s), round4(s_minus_p_s), round4(explosivity_index)}, nil
}

func demoInput() Input { return Input{6.2, 35, 120, 62} }
