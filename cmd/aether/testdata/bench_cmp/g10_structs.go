package main

// bench: category=struct sizes=10000,100000,400000
// Structs: 256 bodies of nested structs updated in place, with vectors
// passed to and returned from functions by value and copied whole.

type vec struct{ x, y, z int }

type body struct {
	pos, vel vec
	mass     int
}

func addv(a, b vec) vec { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }

func scalev(a vec, k int) vec { return vec{a.x * k >> 4, a.y * k >> 4, a.z * k >> 4} }

func clampv(a vec, lim int) vec {
	if a.x > lim || a.x < -lim {
		a.x = -a.x / 2
	}
	if a.y > lim || a.y < -lim {
		a.y = -a.y / 2
	}
	if a.z > lim || a.z < -lim {
		a.z = -a.z / 2
	}
	return a
}

var size = 100000

func main() {
	bodies := make([]body, 256)
	x := uint32(7)
	next := func() int {
		x = x*1664525 + 1013904223
		return int(x>>20) - 2048
	}
	for i := range bodies {
		bodies[i] = body{vec{next(), next(), next()}, vec{next() / 64, next() / 64, next() / 64}, i%7 + 1}
	}
	for step := 0; step < size; step++ {
		for i := range bodies {
			b := &bodies[i]
			b.vel = clampv(addv(b.vel, scalev(b.pos, -b.mass)), 4096)
			b.pos = clampv(addv(b.pos, b.vel), 1<<20)
		}
		if step%64 == 0 {
			bodies[0], bodies[255] = bodies[255], bodies[0]
		}
	}
	s := vec{}
	for _, b := range bodies {
		s = addv(s, b.pos)
	}
	println(s.x, s.y, s.z)
}
