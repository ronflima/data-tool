// -*-mode:go;encoding:utf-8-*-
// Copyright (c) 2026 - Brazuca Studio - All Rights Reserved
// Created: 2026-12-02 by Ronaldo Faria Lima<ronaldo@brazuca.dev>
// This file purpose: Unit tests for splitCsv

package processors

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func readAllCSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return rows
}

func TestSplitCsv(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		rnum      int
		useHeader bool
		want      [][][]string // files -> rows -> fields
	}{
		{
			name:      "headers repeated in every file",
			input:     "h1,h2\na,1\nb,2\nc,3\n",
			rnum:      2,
			useHeader: true,
			want: [][][]string{
				{{"h1", "h2"}, {"a", "1"}, {"b", "2"}},
				{{"h1", "h2"}, {"c", "3"}},
			},
		},
		{
			name:      "empty input with headers creates no files",
			input:     "",
			rnum:      2,
			useHeader: true,
			want:      nil,
		},
		{
			name:      "header-only input creates no files",
			input:     "h1,h2\n",
			rnum:      2,
			useHeader: true,
			want:      nil,
		},
		{
			name:  "empty input creates no files",
			input: "",
			rnum:  2,
			want:  nil,
		},
		{
			name:  "fewer rows than chunk size writes single file",
			input: "a,1\nb,2\n",
			rnum:  5,
			want: [][][]string{
				{{"a", "1"}, {"b", "2"}},
			},
		},
		{
			name:  "exact multiple of chunk size",
			input: "a,1\nb,2\nc,3\nd,4\n",
			rnum:  2,
			want: [][][]string{
				{{"a", "1"}, {"b", "2"}},
				{{"c", "3"}, {"d", "4"}},
			},
		},
		{
			name:  "remainder goes to last file",
			input: "a,1\nb,2\nc,3\nd,4\ne,5\n",
			rnum:  2,
			want: [][][]string{
				{{"a", "1"}, {"b", "2"}},
				{{"c", "3"}, {"d", "4"}},
				{{"e", "5"}},
			},
		},
		{
			name:  "one row per file",
			input: "a,1\nb,2\nc,3\n",
			rnum:  1,
			want: [][][]string{
				{{"a", "1"}},
				{{"b", "2"}},
				{{"c", "3"}},
			},
		},
		{
			name:  "quoted fields preserved without treating first row as header",
			input: "\"a,b\",1\nc,\"d,e\"\n",
			rnum:  1,
			want: [][][]string{
				{{"a,b", "1"}},
				{{"c", "d,e"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bname := filepath.Join(t.TempDir(), "out")
			reader := csv.NewReader(strings.NewReader(tt.input))

			if err := splitCsv(reader, tt.rnum, bname, tt.useHeader); err != nil {
				t.Fatalf("splitCsv: %v", err)
			}

			for i, wantRows := range tt.want {
				path := fmt.Sprintf("%s-%d.csv", bname, i+1)
				got := readAllCSV(t, path)
				if !reflect.DeepEqual(got, wantRows) {
					t.Errorf("file %d: got %#v, want %#v", i+1, got, wantRows)
				}
			}

			extra := fmt.Sprintf("%s-%d.csv", bname, len(tt.want)+1)
			if _, err := os.Stat(extra); !os.IsNotExist(err) {
				t.Errorf("unexpected file %s (stat err=%v)", extra, err)
			}
		})
	}
}
