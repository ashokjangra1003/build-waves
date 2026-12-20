package main

import (
	"fmt"
	"sort"
)

type Input struct {
	Needs map[string][]string `json:"needs"`
}

// Waves arranges dependent build steps into groups that can run in parallel.
func Waves(in Input) ([][]string, error) {
	var zero [][]string
	count := map[string]int{}
	after := map[string][]string{}
	ready := []string{}
	for name, deps := range in.Needs {
		if name == "" {
			return zero, fmt.Errorf("blank step")
		}
		count[name] = len(deps)
		if len(deps) == 0 {
			ready = append(ready, name)
		}
		for _, dep := range deps {
			if _, ok := in.Needs[dep]; !ok {
				return zero, fmt.Errorf("unknown step %s", dep)
			}
			after[dep] = append(after[dep], name)
		}
	}
	waves := [][]string{}
	done := 0
	for len(ready) > 0 {
		sort.Strings(ready)
		waves = append(waves, ready)
		done += len(ready)
		next := []string{}
		for _, x := range ready {
			for _, y := range after[x] {
				count[y]--
				if count[y] == 0 {
					next = append(next, y)
				}
			}
		}
		ready = next
	}
	if done != len(count) {
		return zero, fmt.Errorf("dependency cycle")
	}
	return waves, nil
}
