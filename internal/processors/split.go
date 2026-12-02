// -*-mode:go;encoding:utf-8-*-
// Copyright (c) 2026 - Brazuca Studio - All Rights Reserved
// Created: 2026-11-27 by Ronaldo Faria Lima<ronaldo@brazuca.dev>
// This file purpose: Split processor

package processors

import (
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func closeCsvOutput(outFile *os.File, csvWriter *csv.Writer) error {
	csvWriter.Flush()
	if err := csvWriter.Error(); err != nil {
		outFile.Close()
		return fmt.Errorf("Error flushing CSV output: %s", err)
	}
	if err := outFile.Close(); err != nil {
		return fmt.Errorf("Error closing output file: %s", err)
	}
	return nil
}

func splitCsv(inputCsv *csv.Reader, rnum int, bname string) error {
	var outFile *os.File = nil
	var csvWriter *csv.Writer = nil
	rows := rnum
	fnum := 1

	for {
		row, err := inputCsv.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			if outFile != nil {
				closeCsvOutput(outFile, csvWriter)
			}
			return fmt.Errorf("Error reading CSV: %s", err)
		}
		if rows == rnum {
			if outFile != nil {
				if err := closeCsvOutput(outFile, csvWriter); err != nil {
					return err
				}
			}
			outFile, err = os.Create(fmt.Sprintf("%s-%d.csv", bname, fnum))
			if err != nil {
				return fmt.Errorf("Error creating output file: %s", err)
			}
			fnum += 1
			csvWriter = csv.NewWriter(outFile)
		}
		err = csvWriter.Write(row)
		if err != nil {
			outFile.Close()
			return fmt.Errorf("Error writing data to CSV output: %s", err)
		}
		rows -= 1
		if rows == 0 {
			rows = rnum
		}
	}
	if outFile != nil {
		return closeCsvOutput(outFile, csvWriter)
	}
	return nil
}

func Split(args []string) error {
	cmd := flag.NewFlagSet("split", flag.ExitOnError)
	fname := cmd.String("file", "", "Path for input file")
	rnum := cmd.Int("rows", 100, "Number of rows for each splitted file")
	help := cmd.Bool("?", false, "Prints out help and quits")

	cmd.Parse(args)

	if *help {
		fmt.Println("split: Splits a CSV file into several smaller ones.")
		cmd.Usage()
		return nil
	}

	if *fname == "" {
		cmd.Usage()
		return fmt.Errorf("-file is required")
	}

	f, err := os.Open(*fname)
	if err != nil {
		return fmt.Errorf("Unable to open input file: %s", err)
	}
	defer f.Close()

	bname := strings.TrimSuffix(*fname, filepath.Ext(*fname))
	r := csv.NewReader(f)
	err = splitCsv(r, *rnum, bname)
	if err != nil {
		return fmt.Errorf("Failed to split file: %s", err)
	}

	return nil
}
