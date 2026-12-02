//go:build !tinygo

package bindgen

import (
	"strings"
	"testing"

	"github.com/kjanat/go-modules/wit"
)

func TestGoMapBindings(t *testing.T) {
	const src = `package test:maps;
interface api {
	type table = map<string, u32>;
	echo: func(input: table) -> table;
	pairs: func(input: option<map<string, string>>);
	count: func(input: table) -> u32;
}
interface text {
	roundtrip: func(input: list<string>) -> list<string>;
}
world example {
	import api;
	export api;
	import text;
	export text;
}
`
	res, err := wit.DecodeWIT(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := Go(res, GeneratedBy("test"))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			src, err := file.Bytes()
			if err != nil {
				t.Fatal(err)
			}
			b.Write(src)
		}
	}
	generated := b.String()
	for _, want := range []string{
		"runtime.KeepAlive(_cmArena)\n\treturn uint32(_cmResult[0])",
		"//go:wasmexport test:maps/text#roundtrip\nfunc wasmexport_Roundtrip_memory32",
		"//go:wasmexport cabi_post_test:maps/text#roundtrip",
		"//go:wasmimport test:maps/text roundtrip\nfunc wasmimport_Roundtrip_memory32",
		`"github.com/kjanat/go-modules/cm"`,
		"type Table cm.Map[string, uint32]",
		"func Echo(input Table) (result Table)",
		"input0, input1 := cm.LowerMap[cm.Tuple[string, uint32]](input)",
		"func wasmimport_Echo(input0 *cm.Tuple[string, uint32], input1 uint32, result *Table)",
		"input := cm.LiftMap[Table]((*cm.Tuple[string, uint32])(input0), (uint32)(input1))",
		"func Pairs(input cm.Option[cm.Map[string, string]])",
		"v1, v2 := cm.LowerMap[[2]string](*some)",
		"cm.LiftMap[cm.Map[string, string]]((*[2]string)(f1), (uint32)(f2))",
	} {
		if !strings.Contains(generated, want) {
			t.Errorf("generated Go is missing %q", want)
		}
	}
	const custom = "example.com/custom/cm"
	pkgs, err = Go(res, GeneratedBy("test"), CMPackage(custom))
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range pkgs {
		if file := pkg.Files["map_abi_wasip1.go"]; file != nil {
			if _, ok := file.Imports[custom+"/wasm32"]; !ok {
				t.Errorf("map binding imports = %v, want %s/wasm32", file.Imports, custom)
			}
			if _, ok := file.Imports[cmPackage+"/wasm32"]; ok {
				t.Errorf("map binding also imports default runtime %s/wasm32", cmPackage)
			}
			return
		}
	}
	t.Fatal("no standard Go map binding was generated")
}

func TestScalarAliasWithUnusedMap(t *testing.T) {
	const src = `package test:features;
interface types {
	type scalar = u32;
	type table = map<string, u32>;
}
interface api {
	use types.{scalar};
	echo: func(v: scalar) -> scalar;
	echo-text: func(v: string) -> string;
}
world simple { export api; }
`
	res, err := wit.DecodeWIT(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := Go(res, World("simple"))
	if err != nil {
		t.Fatal(err)
	}
	var echo bool
	for _, pkg := range pkgs {
		if pkg.Files["map_abi_wasip1.go"] != nil {
			t.Fatal("unused map selected the standard Go map ABI")
		}
		for _, file := range pkg.Files {
			src, err := file.Bytes()
			if err != nil {
				t.Fatal(err)
			}
			echo = echo || strings.Contains(string(src), "Echo func(")
		}
	}
	if !echo {
		t.Fatal("scalar callback missing from generated bindings")
	}
}
