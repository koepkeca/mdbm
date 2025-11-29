package main

import (
	"bytes"
	"flag"
	"log"
	"os"

	"github.com/koepkeca/mdbm"
)

const (
	maxElements = 8192
)

func main() {
	confFile := flag.String("c", "default.conf", "Path to json configuration file - see readme for details")
	flag.Parse()
	rdp := randomDataPool{}
	log.Printf("Loading Random Data Pool")
	e := rdp.Load()
	if e != nil {
		panic(e)
	}
	testDataSet := []dataElement{}
	log.Printf("Generating Random Elements")
	for i := 0; i < maxElements; i++ {
		next := rdp.NewDataElement()
		testDataSet = append(testDataSet, next)
	}
	cf, e := os.ReadFile(*confFile)
	if e != nil {
		log.Printf("Error: unable to read configuration file %s [%s]", *confFile, e)
		return
	}
	cfByte := bytes.NewBuffer(cf)
	s, e := mdbm.New(cfByte)
	if e != nil {
		log.Printf("Error: Configuration error: %s", e)
		return
	}
	e = s.AddStmt("test", "INSERT INTO example_table (example_data_1, example_data_2, example_data_3, example_data_4) VALUES (?,?,?,?)")
	if e != nil {
		log.Printf("Error: Unable to add insert statement to manager: %s", e)
		return
	}
	e = s.AddStmt("truncate", "TRUNCATE example_table")
	if e != nil {
		log.Printf("Error: Unable to add truncate statement to manager: %s", e)
		return
	}
	log.Printf("Truncating table")
	trunc, e := s.GetStmt("truncate")
	if e != nil {
		log.Printf("Error: Unable to get truncate statement: %s", e)
		return
	}
	trunc.Exec()
	stmt, e := s.GetStmt("test")
	if e != nil {
		log.Printf("Error: Unable to get insert statement: %s", e)
		return
	}
	log.Printf("Loading random data into database sequentially")
	for _, next := range testDataSet {
		stmt.Exec(next.element_zero, next.element_one, next.element_two, next.element_three)
	}
	log.Printf("Done.. Shutting Down.")
	s.Close()
}
