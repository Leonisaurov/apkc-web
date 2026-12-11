package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Follow the dependencies actually emitted by the classfile writer, including
// InnerClasses entries. External classes absent from the AOSP API are not invented.
var refsD19 = regexp.MustCompile(`L([A-Za-z0-9_$/]+)[;<]`)

func cierreClasesD19(a *api, seeds map[string]bool) ([]*apiClase, error) {
	byInternal := map[string]*apiClase{}
	children := map[string][]*apiClase{}
	for _, c := range a.clases {
		byInternal[c.interno] = c
		if i := strings.LastIndex(c.interno, "$"); i >= 0 {
			children[c.interno[:i]] = append(children[c.interno[:i]], c)
		}
	}
	seen := map[string]bool{}
	queue := []*apiClase{}
	add := func(c *apiClase) {
		if c != nil && !seen[c.interno] {
			seen[c.interno] = true
			queue = append(queue, c)
		}
	}
	if len(seeds) == 0 {
		for _, c := range a.clases {
			add(c)
		}
	} else {
		for n := range seeds {
			c := a.clases[n]
			if c == nil {
				c = byInternal[n]
			}
			if c == nil {
				return nil, fmt.Errorf("unknown -only class: %s", n)
			}
			add(c)
		}
	}
	refs := func(s string) {
		for _, m := range refsD19.FindAllStringSubmatch(s, -1) {
			add(byInternal[m[1]])
		}
	}
	for i := 0; i < len(queue); i++ {
		c := queue[i]
		add(byInternal[c.super])
		for _, v := range c.interfaces {
			add(byInternal[v])
		}
		if j := strings.LastIndex(c.interno, "$"); j >= 0 {
			add(byInternal[c.interno[:j]])
		}
		for _, v := range children[c.interno] {
			add(v)
		}
		for _, f := range c.campos {
			refs(f.desc)
		}
		for _, m := range c.metodos {
			refs(m.desc)
			refs(m.signature)
		}
	}
	return queue, nil
}
