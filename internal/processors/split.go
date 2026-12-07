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
		return fmt.Errorf("error flushing CSV output: %w", err)
	}
	if err := outFile.Close(); err != nil {
		return fmt.Errorf("error closing output file: %w", err)
	}
	return nil
}

func splitCsv(inputCsv *csv.Reader, rnum int, bname string, useHeader bool) error {
	var outFile *os.File = nil
	var csvWriter *csv.Writer = nil
	var header []string
	var err error

	rows := rnum
	fnum := 1

	if useHeader {
		header, err = inputCsv.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("failed to read the file header: %w", err)
		}
	}

	for {
		row, err := inputCsv.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			if outFile != nil {
				closeCsvOutput(outFile, csvWriter)
			}
			return fmt.Errorf("error reading CSV: %w", err)
		}
		if rows == rnum {
			if outFile != nil {
				if err := closeCsvOutput(outFile, csvWriter); err != nil {
					return err
				}
			}
			outFile, err = os.Create(fmt.Sprintf("%s-%d.csv", bname, fnum))
			if err != nil {
				return fmt.Errorf("error creating output file: %w", err)
			}
			fnum += 1
			csvWriter = csv.NewWriter(outFile)
			if useHeader {
				if err := csvWriter.Write(header); err != nil {
					closeCsvOutput(outFile, csvWriter)
					return fmt.Errorf("failed to write header to output file: %w", err)
				}
			}
		}
		err = csvWriter.Write(row)
		if err != nil {
			closeCsvOutput(outFile, csvWriter)
			return fmt.Errorf("error writing data to CSV output: %w", err)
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
	useHeader := cmd.Bool("header", false, "Consider the first row as a header")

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

	if *rnum < 1 {
		cmd.Usage()
		return fmt.Errorf("-rows must be at least 1")
	}

	f, err := os.Open(*fname)
	if err != nil {
		return fmt.Errorf("unable to open input file: %w", err)
	}
	defer f.Close()

	bname := strings.TrimSuffix(*fname, filepath.Ext(*fname))
	r := csv.NewReader(f)
	err = splitCsv(r, *rnum, bname, *useHeader)
	if err != nil {
		return fmt.Errorf("failed to split file: %w", err)
	}

	return nil
}
