package main

// bench: category=string sizes=100000,1000000,5000000
// Strings: words made from bytes, concatenated, compared, scanned byte by
// byte for a substring, and converted between string and []byte.

func count(s, sub string) int {
	n := 0
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			n++
		}
	}
	return n
}

var size = 1000000

func main() {
	n := size
	x := uint32(99)
	words := make([]string, 0, 64)
	buf := make([]byte, 0, 16)
	for i := 0; i < 64; i++ {
		buf = buf[:0]
		for k := 0; k < 3+i%6; k++ {
			x = x*1664525 + 1013904223
			buf = append(buf, byte('a'+x>>24%6))
		}
		words = append(words, string(buf))
	}
	line := ""
	total, less, hits := 0, 0, 0
	for i := 0; i < n; i++ {
		w := words[i%len(words)]
		line += w
		if len(line) > 200 {
			hits += count(line, "abc")
			b := []byte(line)
			b[0] = 'z'
			total += len(string(b[:len(b)/2]))
			line = w + " "
		}
		if w < words[(i*7)%len(words)] {
			less++
		}
	}
	println(total, less, hits, len(line))
}
