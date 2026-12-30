package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
)

const (
	Duration   = 2
	SampleRate = 44100
	Frequency  = 440
)

func generateSine() {
	var (
		start float64 = 1.0
		end   float64 = 1.0e-4
	)
	nsamps := Duration * SampleRate
	decayfac := math.Pow(end/start, 1.0/float64(nsamps))
	tau := math.Pi * 2
	file := "out.bin"
	f, _ := os.Create(file)
	var angle = tau / float64(nsamps)
	for i := 0; i < nsamps; i++ {
		samp := math.Sin(angle * Frequency * float64(i))
		samp *= start
		start *= decayfac
		var buf [8]byte
		binary.LittleEndian.PutUint32(buf[:], math.Float32bits(float32(samp)))
		bw, _ := f.Write(buf[:])
		fmt.Printf("\rWrote: %v bytes to %s", bw, file)
	}

}

func generateSqr() {
	var (
		start float64 = 1.0
		end   float64 = 1.0e-4
	)
	nsamps := Duration * SampleRate
	decayfac := math.Pow(end/start, 1.0/float64(nsamps))
	tau := math.Pi * 2
	file := "out.bin"
	f, _ := os.Create(file)
	var angle = tau / float64(nsamps)
	for i := 0; i < nsamps; i++ {
		samp := math.Sin(angle * Frequency * float64(i))
		if samp > 0 {
			samp = 1.0
		} else {
			samp = -1.0
		}
		samp *= start
		start *= decayfac
		var buf [8]byte
		binary.LittleEndian.PutUint32(buf[:], math.Float32bits(float32(samp)))
		bw, _ := f.Write(buf[:])
		fmt.Printf("\rWrote: %v bytes to %s", bw, file)
	}

}
func generateTri() {
	var (
		start float64 = 1.0
		end   float64 = 1.0e-4
	)
	nsamps := Duration * SampleRate
	decayfac := math.Pow(end/start, 1.0/float64(nsamps))
	tau := math.Pi * 2
	file := "out.bin"
	f, _ := os.Create(file)
	var angle = tau / float64(nsamps)
	for i := 0; i < nsamps; i++ {
		samp := math.Sin(angle * Frequency * float64(i))
		if samp > 0 {
			samp = 1.0
		} else {
			samp = -1.0
		}
		samp *= start
		start *= decayfac
		var buf [8]byte
		binary.LittleEndian.PutUint32(buf[:], math.Float32bits(float32(samp)))
		bw, _ := f.Write(buf[:])
		fmt.Printf("\rWrote: %v bytes to %s", bw, file)
	}

}
func main() {
	generateSqr()
}
