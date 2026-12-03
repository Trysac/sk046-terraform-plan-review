package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const usageText = `tfplanrev reviews a terraform show -json plan. Files only, no network.

Usage:
  tfplanrev review <plan.json|-> [--format json|md] [--prices prices.yaml] [--fail-on delete|replace|cost:N]
  tfplanrev cost <plan.json|-> [--format json|md] [--prices prices.yaml]
  tfplanrev rules [--format json|md]
  tfplanrev --version | --help

Exit codes: 0 no risks over the threshold, 1 risks found, 2 usage or input error.
`

const defaultCostThreshold = 100.0

type opts struct {
	input    string
	format   string
	prices   string
	failOn   []string
	haveFail bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func usageErr(errw io.Writer, msg string) int {
	fmt.Fprintf(errw, "error: %s\n", msg)
	return 2
}

func parseOpts(args []string) (*opts, error) {
	o := &opts{format: "md"}
	for i := 0; i < len(args); i++ {
		a := args[i]
		val := func() (string, error) {
			if i+1 >= len(args) {
				return "", fmt.Errorf("%s needs a value", a)
			}
			i++
			return args[i], nil
		}
		switch a {
		case "--format":
			v, err := val()
			if err != nil {
				return nil, err
			}
			if v != "json" && v != "md" {
				return nil, fmt.Errorf("unknown format %q", v)
			}
			o.format = v
		case "--prices":
			v, err := val()
			if err != nil {
				return nil, err
			}
			o.prices = v
		case "--fail-on":
			v, err := val()
			if err != nil {
				return nil, err
			}
			o.haveFail = true
			for _, part := range strings.Split(v, ",") {
				part = strings.TrimSpace(part)
				if part == "delete" || part == "replace" {
					o.failOn = append(o.failOn, part)
				} else if n, ok := strings.CutPrefix(part, "cost:"); ok {
					if f, err := strconv.ParseFloat(n, 64); err != nil || f < 0 {
						return nil, fmt.Errorf("bad cost threshold %q", part)
					}
					o.failOn = append(o.failOn, part)
				} else {
					return nil, fmt.Errorf("unknown --fail-on value %q", part)
				}
			}
		default:
			if strings.HasPrefix(a, "-") && a != "-" {
				return nil, fmt.Errorf("unknown flag %s", a)
			}
			if o.input != "" {
				return nil, fmt.Errorf("unexpected argument %s", a)
			}
			o.input = a
		}
	}
	return o, nil
}

func run(args []string, stdin io.Reader, out, errw io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(errw, usageText)
		return 2
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Fprintf(out, "tfplanrev %s\n", version)
		return 0
	case "--help", "-h", "help":
		fmt.Fprint(out, usageText)
		return 0
	}
	cmd := args[0]
	if cmd != "review" && cmd != "cost" && cmd != "rules" {
		return usageErr(errw, "unknown command "+cmd)
	}
	o, err := parseOpts(args[1:])
	if err != nil {
		return usageErr(errw, err.Error())
	}
	if cmd == "rules" {
		writeRules(out, o.format)
		return 0
	}
	if o.input == "" {
		return usageErr(errw, "missing plan file")
	}
	var data []byte
	name := o.input
	if o.input == "-" {
		data, err = io.ReadAll(stdin)
		name = "stdin"
	} else {
		data, err = os.ReadFile(o.input)
		name = filepath.ToSlash(o.input)
	}
	if err != nil {
		return usageErr(errw, "cannot read "+name)
	}
	plan, err := ParsePlan(data)
	if err != nil {
		return usageErr(errw, name+": "+err.Error())
	}
	var prices map[string]float64
	if o.prices != "" {
		if prices, err = LoadPrices(o.prices); err != nil {
			return usageErr(errw, err.Error())
		}
	}
	threshold := defaultCostThreshold
	for _, f := range o.failOn {
		if n, ok := strings.CutPrefix(f, "cost:"); ok {
			threshold, _ = strconv.ParseFloat(n, 64)
		}
	}
	a := Analyze(name, plan, prices, threshold)
	c := ComputeCost(a, prices)
	if cmd == "cost" {
		if o.format == "json" {
			writeJSON(out, c)
		} else {
			fmt.Fprintf(out, "# Terraform plan cost\n\nPlan: %s\n\n", name)
			writeCostMD(out, c)
		}
		return 0
	}
	r := buildReport(a, c)
	if o.format == "json" {
		writeJSON(out, r)
	} else {
		writeMD(out, r)
	}
	if !o.haveFail {
		if len(a.Findings) > 0 {
			return 1
		}
		return 0
	}
	for _, f := range o.failOn {
		switch {
		case f == "delete" && has(a, "SK046-R01"):
			return 1
		case f == "replace" && has(a, "SK046-R02"):
			return 1
		case strings.HasPrefix(f, "cost:") && has(a, "SK046-R06"):
			return 1
		}
	}
	return 0
}

func has(a *Analysis, rule string) bool {
	for _, f := range a.Findings {
		if f.Rule == rule {
			return true
		}
	}
	return false
}
