// -*-mode:go;encoding:utf-8-*-
// Copyright (c) 2026 - Brazuca Studio - All Rights Reserved
// Created: 2026-11-26 by Ronaldo Faria Lima<ronaldo@brazuca.dev>
// This file purpose: Main entry point for the data tool application

package main

import (
	"data-tool/internal/processors"
	"fmt"
	"os"
)

func main() {
	var cmds = map[string]processors.Processor{
		"split": processors.Split,
	}

	if len(os.Args) < 2 {
		fmt.Printf("Usage: %s <command> [switches]\n", os.Args[0])
		os.Exit(1)
	}

	if os.Args[1] == "-?" {
		fmt.Println("Available commands:")
		for k := range cmds {
			c := cmds[k]
			c([]string{"-?"})
		}
		os.Exit(0)
	}

	cmd := cmds[os.Args[1]]
	if cmd == nil {
		fmt.Printf("Command %s not recognized\n", os.Args[1])
		os.Exit(1)
	}

	err := cmd(os.Args[2:])
	if err != nil {
		fmt.Println("Error: ", err)
		os.Exit(1)
	}
}
