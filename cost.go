package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// defaultPrices are rough monthly USD figures per resource, chosen by the author.
// They are not live prices and ignore size, region and usage.
var defaultPrices = map[string]float64{
	"aws_instance": 70, "aws_db_instance": 130, "aws_rds_cluster": 200, "aws_nat_gateway": 33, "aws_lb": 20,
	"aws_alb": 20, "aws_ebs_volume": 10, "aws_s3_bucket": 5, "aws_elasticache_cluster": 50, "aws_eks_cluster": 73,
	"aws_lambda_function": 1, "aws_dynamodb_table": 10, "aws_kms_key": 1,
	"azurerm_linux_virtual_machine": 70, "azurerm_windows_virtual_machine": 120, "azurerm_mssql_database": 150,
	"azurerm_kubernetes_cluster": 75, "azurerm_managed_disk": 10, "azurerm_storage_account": 5, "azurerm_lb": 20,
	"google_compute_instance": 65, "google_sql_database_instance": 120, "google_container_cluster": 73,
	"google_compute_disk": 8, "google_storage_bucket": 5,
}

type CostLine struct {
	Type    string  `json:"type"`
	Count   int     `json:"count"`
	Monthly float64 `json:"monthly_delta"`
}

type Cost struct {
	Label        string     `json:"label"`
	Currency     string     `json:"currency"`
	MonthlyDelta float64    `json:"monthly_delta"`
	ByType       []CostLine `json:"by_type"`
	Unpriced     []string   `json:"unpriced_types"`
	Assumptions  []string   `json:"assumptions"`
}

// LoadPrices reads a flat "type: number" file; an optional leading "prices:" line is accepted.
func LoadPrices(path string) (map[string]float64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read prices file %s", path)
	}
	out := map[string]float64{}
	for i, line := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
		if h := strings.Index(line, "#"); h >= 0 {
			line = line[:h]
		}
		line = strings.TrimSpace(line)
		if line == "" || line == "prices:" {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			return nil, fmt.Errorf("prices file line %d: expected 'type: number'", i+1)
		}
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil || f < 0 {
			return nil, fmt.Errorf("prices file line %d: price must be a non-negative number", i+1)
		}
		out[strings.TrimSpace(k)] = f
	}
	return out, nil
}

func ComputeCost(a *Analysis, prices map[string]float64) Cost {
	if prices == nil {
		prices = defaultPrices
	}
	count := map[string]int{}
	seen := map[string]bool{}
	for _, it := range a.deltaItems {
		seen[it.typ] = true
		count[it.typ] += it.count
	}
	c := Cost{Label: "approximate", Currency: "USD", ByType: []CostLine{}, Unpriced: []string{}}
	types := make([]string, 0, len(seen))
	for t := range seen {
		types = append(types, t)
	}
	sort.Strings(types)
	for _, t := range types {
		price, ok := prices[t]
		if !ok {
			c.Unpriced = append(c.Unpriced, t)
			continue
		}
		if count[t] == 0 {
			continue
		}
		m := price * float64(count[t])
		c.ByType = append(c.ByType, CostLine{Type: t, Count: count[t], Monthly: m})
		c.MonthlyDelta += m
	}
	c.Assumptions = []string{
		"approximate monthly figures per resource type chosen by the author, not live prices",
		"each created resource adds its type price, each deleted resource subtracts it, replacements and updates count as zero",
		"size, region, usage, data transfer, discounts and taxes are ignored",
		"resource types missing from the price table are listed as unpriced and count as zero",
	}
	return c
}
