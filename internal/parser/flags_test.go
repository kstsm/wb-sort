package parser

import (
    "reflect"
    "testing"
)

func TestNormalizeArgs_Combinations(t *testing.T) {
    in := []string{"-nr", "-k2", "-k=3", "-k", "4", "--", "file"}
    got := normalizeArgs(in)
    want := []string{"-n", "-r", "-k", "2", "-k", "3", "-k", "4", "--", "file"}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("normalizeArgs: got %v, want %v", got, want)
    }
}

func TestValidateFlags_MutualExclusive(t *testing.T) {
    cases := []Flags{
        {Numeric: true, Month: true},
        {Numeric: true, Human: true},
        {Month: true, Human: true},
        {Column: -1},
    }
    for _, c := range cases {
        if err := validateFlags(&c); err == nil {
            t.Fatalf("expected error for case: %+v", c)
        }
    }
}

func TestToConfig_Mapping(t *testing.T) {
    f := &Flags{
        Column: 2, Numeric: true, Reverse: true, Unique: true,
        Month: false, IgnoreBlanks: true, CheckSorted: true, Human: false,
    }
    cfg := f.ToConfig()
    if cfg.Column != 2 || !cfg.Numeric || !cfg.Reverse || !cfg.Unique || cfg.Month || !cfg.IgnoreBlanks || !cfg.CheckSorted || cfg.Human {
        t.Fatalf("unexpected config mapping: %+v", cfg)
    }
}


