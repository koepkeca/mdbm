package main

import (
	"bytes"
	"math/rand"
	"os"
	"time"
)

type dataElement struct {
	element_zero  string
	element_one   string
	element_two   int32
	element_three int32
}

type randomDataPool struct {
	words []string
	sz    int64
}

func (r *randomDataPool) Load() (e error) {
	srcFile := "/usr/share/dict/words"
	fB, e := os.ReadFile(srcFile)
	if e != nil {
		return
	}
	tmpByte := bytes.Split(fB, []byte("\n"))
	for _, next := range tmpByte {
		r.words = append(r.words, string(next))
		r.sz = r.sz + 1
	}
	return
}

func (r *randomDataPool) NewDataElement() (d dataElement) {
	rand.Seed(time.Now().UTC().UnixNano())
	d.element_zero = r.words[rand.Int63n(r.sz-1)]
	d.element_one = r.words[rand.Int63n(r.sz-1)]
	d.element_two = rand.Int31()
	d.element_three = rand.Int31()
	return
}
