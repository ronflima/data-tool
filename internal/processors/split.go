// -*-mode:go;encoding:utf-8-*-
// Copyright (c) 2026 - Brazuca Studio - All Rights Reserved
// Created: 2026-11-27 by Ronaldo Faria Lima<ronaldo@sparta>
// This file purpose: Split processor

package processors

import (
	"flag"
	"fmt"
)

func Split(args []string) error {
	cmd := flag.NewFlagSet("split", flag.ExitOnError)
	fname := cmd.String("f", "", "Path for input file")
	help := cmd.Bool("?", false, "Prints out help and quits")

	cmd.Parse(args)

	if *help {
		fmt.Println("split: Splits a CSV file into several smaller ones.")
		cmd.Usage()
		return nil
	}

	if *fname == "" {
		cmd.Usage()
		return fmt.Errorf("-f is required")
	}

	return nil
}
