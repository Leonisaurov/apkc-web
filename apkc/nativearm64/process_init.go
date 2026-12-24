package nativearm64

import (
	"bytes"
	"debug/elf"
	"errors"
	"fmt"
	"math"
)

const processInitArrayLimit = maxImageSpan

func processELFInitializerOrder(mainData []byte, mainImage *Image, mainNode *processLinkNode,
	nodes map[string]*processLinkNode, images map[string]*Image) (processELFInitializers, []processELFInitializers, error) {
	if mainImage == nil || mainNode == nil {
		return processELFInitializers{}, nil, fmt.Errorf("main ELF image is missing from initializer graph")
	}
	preinit, err := readProcessELFInitializers(mainData, mainImage, true)
	if err != nil {
		return processELFInitializers{}, nil, fmt.Errorf("read main ELF initializers: %w", err)
	}
	ordered := make([]processELFInitializers, 0, len(nodes)+1)
	visited := make(map[string]bool, len(nodes)+1)
	visiting := make(map[string]bool, len(nodes)+1)
	var visit func(*processLinkNode, *Image, []byte) error
	visit = func(node *processLinkNode, image *Image, data []byte) error {
		if node == nil || node.builtin != nil {
			return nil
		}
		key := node.soname
		if node == mainNode {
			key = "<main>"
		}
		if visited[key] || visiting[key] {
			return nil
		}
		visiting[key] = true
		if node.probe != nil {
			for _, needed := range node.probe.Needed {
				dependency := nodes[needed]
				if dependency == nil {
					return fmt.Errorf("initializer graph for %q is missing dependency %q", node.soname, needed)
				}
				if dependency.builtin != nil {
					continue
				}
				dependencyImage := images[needed]
				if dependencyImage == nil {
					return fmt.Errorf("initializer graph has no mapped image for %q", needed)
				}
				if err := visit(dependency, dependencyImage, dependency.data); err != nil {
					return err
				}
			}
		}
		metadata, err := readProcessELFInitializers(data, image, node == mainNode)
		if err != nil {
			return fmt.Errorf("read %q initializers: %w", key, err)
		}
		if metadata.Init != 0 || metadata.InitArraySize != 0 {
			ordered = append(ordered, metadata)
		}
		delete(visiting, key)
		visited[key] = true
		return nil
	}
	for _, preload := range mainNode.preloads {
		image := images[preload.soname]
		if image == nil {
			return processELFInitializers{}, nil, fmt.Errorf("initializer graph has no mapped LD_PRELOAD image %q", preload.soname)
		}
		if err := visit(preload, image, preload.data); err != nil {
			return processELFInitializers{}, nil, err
		}
	}
	if err := visit(mainNode, mainImage, mainData); err != nil {
		return processELFInitializers{}, nil, err
	}
	preinit.InitArray, preinit.InitArraySize = preinit.PreinitArray, preinit.PreinitArraySize
	preinit.Init, preinit.PreinitArray, preinit.PreinitArraySize = 0, 0, 0
	return preinit, ordered, nil
}

func readProcessELFInitializers(data []byte, image *Image, allowPreinit bool) (processELFInitializers, error) {
	if image == nil {
		return processELFInitializers{}, fmt.Errorf("ELF image is nil")
	}
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return processELFInitializers{}, fmt.Errorf("read ELF dynamic metadata: %w", err)
	}
	dynamic, dynamicErr := readDynamicInfo(f.Progs)
	if dynamicErr != nil && !errors.Is(dynamicErr, errNoPTDynamic) {
		return processELFInitializers{}, fmt.Errorf("read PT_DYNAMIC initializer tags: %w", dynamicErr)
	}
	metadata := processELFInitializers{SONAME: image.SONAME, Main: allowPreinit}
	init, hasInit, err := processDynamicValue(f, dynamic, elf.DT_INIT)
	if err != nil {
		return processELFInitializers{}, err
	}
	if hasInit && init != 0 {
		if init > math.MaxUint64-image.Base {
			return processELFInitializers{}, fmt.Errorf("DT_INIT address overflows")
		}
		metadata.Init = image.Base + init
		if !imageAddressCovers(image, metadata.Init, 4) {
			return processELFInitializers{}, fmt.Errorf("DT_INIT address %#x is outside mapped image %q", metadata.Init, image.SONAME)
		}
	}
	fini, hasFini, err := processDynamicValue(f, dynamic, elf.DT_FINI)
	if err != nil {
		return processELFInitializers{}, err
	}
	if hasFini && fini != 0 {
		if fini > math.MaxUint64-image.Base {
			return processELFInitializers{}, fmt.Errorf("DT_FINI address overflows")
		}
		metadata.Fini = image.Base + fini
		if !imageAddressCovers(image, metadata.Fini, 4) {
			return processELFInitializers{}, fmt.Errorf("DT_FINI address %#x is outside mapped image %q", metadata.Fini, image.SONAME)
		}
	}
	metadata.InitArray, metadata.InitArraySize, err = processDynamicArray(f, dynamic, image, elf.DT_INIT_ARRAY,
		elf.DT_INIT_ARRAYSZ, ".init_array")
	if err != nil {
		return processELFInitializers{}, err
	}
	metadata.FiniArray, metadata.FiniArraySize, err = processDynamicArray(f, dynamic, image, elf.DT_FINI_ARRAY,
		elf.DT_FINI_ARRAYSZ, ".fini_array")
	if err != nil {
		return processELFInitializers{}, err
	}
	if allowPreinit {
		metadata.PreinitArray, metadata.PreinitArraySize, err = processDynamicArray(f, dynamic, image, elf.DT_PREINIT_ARRAY, elf.DT_PREINIT_ARRAYSZ,
			".preinit_array")
		if err != nil {
			return processELFInitializers{}, err
		}
	}
	return metadata, nil
}

func processDynamicArray(f *elf.File, dynamic dynamicInfo, image *Image, addressTag, sizeTag elf.DynTag,
	sectionName string) (uint64, uint64, error) {
	addressValue, hasAddress, err := processDynamicValue(f, dynamic, addressTag)
	if err != nil {
		return 0, 0, err
	}
	size, hasSize, err := processDynamicValue(f, dynamic, sizeTag)
	if err != nil {
		return 0, 0, err
	}
	if !hasAddress && !hasSize {
		for _, section := range f.Sections {
			if section.Name != sectionName {
				continue
			}
			addressValue, size = section.Addr, section.Size
			hasAddress, hasSize = true, true
			break
		}
	}
	if !hasAddress && !hasSize {
		return 0, 0, nil
	}
	if !hasAddress || !hasSize {
		return 0, 0, fmt.Errorf("%s has an address without a size or a size without an address", addressTag)
	}
	if size > processInitArrayLimit || size%8 != 0 {
		return 0, 0, fmt.Errorf("%s size %d is unaligned or exceeds %d", addressTag, size, processInitArrayLimit)
	}
	if size == 0 {
		return 0, 0, nil
	}
	if addressValue == 0 || addressValue > math.MaxUint64-image.Base {
		return 0, 0, fmt.Errorf("%s address is zero or overflows", addressTag)
	}
	address := image.Base + addressValue
	if !imageAddressCovers(image, address, size) {
		return 0, 0, fmt.Errorf("%s range [%#x,%#x) is outside mapped image %q", addressTag,
			address, address+size, image.SONAME)
	}
	return address, size, nil
}

func processDynamicValue(f *elf.File, dynamic dynamicInfo, tag elf.DynTag) (uint64, bool, error) {
	if dynamic != nil {
		value, exists := dynamic[tag]
		return value, exists, nil
	}
	values, err := f.DynValue(tag)
	if err != nil {
		return 0, false, err
	}
	if len(values) == 0 {
		return 0, false, nil
	}
	if len(values) != 1 {
		return 0, false, fmt.Errorf("%s has %d dynamic values; expected one", tag, len(values))
	}
	return values[0], true, nil
}

func imageAddressCovers(image *Image, address, size uint64) bool {
	if image == nil || address < image.Base+image.MinVAddr || size > image.MaxVAddr-image.MinVAddr {
		return false
	}
	start := address - image.Base
	return start <= image.MaxVAddr && size <= image.MaxVAddr-start
}

func runProcessELFInitializers(process *LinkedProcess, cpu *CPU, result *ProcessResult, instructionLimit uint64) error {
	if process == nil || cpu == nil || result == nil {
		return fmt.Errorf("ELF initializer runner has incomplete process state")
	}
	if process.TLS > math.MaxUint64-24 {
		return fmt.Errorf("Bionic preinit TLS slot address overflows")
	}
	kab, err := cpu.Memory.ReadUint(process.TLS+24, 8)
	if err != nil {
		return fmt.Errorf("read Bionic preinit KernelArgumentBlock pointer: %#x: %w", kab, err)
	}
	if kab == 0 {
		return fmt.Errorf("Bionic preinit KernelArgumentBlock pointer is NULL")
	}
	if !cpu.Memory.Covers(kab, processKernelArgsSize) {
		return fmt.Errorf("Bionic preinit KernelArgumentBlock at %#x is not mapped", kab)
	}
	stackTop := process.StackPointer
	call := func(address uint64, owner, kind string) error {
		if address == 0 || address == math.MaxUint64 {
			return nil
		}
		if result.Steps >= instructionLimit {
			return fmt.Errorf("AArch64 process instruction limit %d exhausted before %s in %q",
				instructionLimit, kind, owner)
		}
		cpu.MaxSteps = instructionLimit - result.Steps
		// Bionic invokes ELF constructor callbacks as void(void); their argument registers are unspecified.
		_, callErr := cpu.Call(address, 0xdeadbeef, stackTop, nil, nil)
		result.Steps += cpu.Steps
		if callErr != nil {
			return fmt.Errorf("run %s for %q at %s (LR %s): %w", kind, owner,
				linkedProcessAddress(process, address), linkedProcessAddress(process, cpu.X[30]), callErr)
		}
		return nil
	}
	if process.preinit.InitArraySize != 0 {
		if err := runProcessInitArray(process, cpu, result, instructionLimit, process.preinit, stackTop); err != nil {
			return fmt.Errorf("run main DT_PREINIT_ARRAY: %w", err)
		}
	}
	for _, image := range process.initOrder {
		if err := call(image.Init, image.SONAME, "DT_INIT"); err != nil {
			return err
		}
		// Android's executable entry calls Bionic __libc_init, which runs its own init array.
		// The dynamic linker runs the main image's DT_INIT here but must not invoke its array too.
		if image.Main {
			continue
		}
		if err := runProcessInitArray(process, cpu, result, instructionLimit, image, stackTop); err != nil {
			return err
		}
	}
	return nil
}

func runProcessInitArray(process *LinkedProcess, cpu *CPU, result *ProcessResult, instructionLimit uint64,
	image processELFInitializers, stackTop uint64) error {
	for offset := uint64(0); offset < image.InitArraySize; offset += 8 {
		entry, err := cpu.Memory.ReadUint(image.InitArray+offset, 8)
		if err != nil {
			return fmt.Errorf("read DT_INIT_ARRAY[%d] for %q: %w", offset/8, image.SONAME, err)
		}
		if entry == 0 || entry == math.MaxUint64 {
			continue
		}
		if result.Steps >= instructionLimit {
			return fmt.Errorf("AArch64 process instruction limit %d exhausted before %q DT_INIT_ARRAY[%d]",
				instructionLimit, image.SONAME, offset/8)
		}
		cpu.MaxSteps = instructionLimit - result.Steps
		_, callErr := cpu.Call(entry, 0xdeadbeef, stackTop, nil, nil)
		result.Steps += cpu.Steps
		if callErr != nil {
			return fmt.Errorf("run %q DT_INIT_ARRAY[%d] at %s (LR %s): %w", image.SONAME, offset/8,
				linkedProcessAddress(process, entry), linkedProcessAddress(process, cpu.X[30]), callErr)
		}
	}
	return nil
}
