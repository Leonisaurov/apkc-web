package main

import (
	"encoding/binary"
	"fmt"
)

// dexEncodedAnnotation/value retain the class-file data needed by java.lang.Class reflection. Values
// are decoded structurally so unsupported members can be skipped without losing the next element.
type dexEncodedAnnotation struct {
	typeOf   string
	elements map[string]dexEncodedValue
}

type dexEncodedValue struct {
	kind       byte
	raw        uint64
	text       string
	member     string
	width      byte
	items      []dexEncodedValue
	annotation *dexEncodedAnnotation
}

type dexRuntimeAnnotation struct {
	visibility byte
	dexEncodedAnnotation
}

const maxDexAnnotationElements = 1 << 16

// classAnnotation returns a direct class annotation. Method, field and parameter annotations have
// their own directory entries and are deliberately left for a separate reflection surface.
func (d *dexFile) classAnnotation(classDescriptor, annotationDescriptor string) (dexRuntimeAnnotation, bool, error) {
	return d.classAnnotationWithVisibility(classDescriptor, annotationDescriptor, visibilidadRuntime)
}

func (d *dexFile) classAnnotationWithVisibility(classDescriptor, annotationDescriptor string, wantedVisibility byte) (dexRuntimeAnnotation, bool, error) {
	if d == nil {
		return dexRuntimeAnnotation{}, false, nil
	}
	var class *dexClass
	for i := range d.classes {
		if d.classes[i].name == classDescriptor {
			class = &d.classes[i]
			break
		}
	}
	if class == nil || class.annotationsOff == 0 {
		return dexRuntimeAnnotation{}, false, nil
	}
	if err := rangoDex(d.raw, class.annotationsOff, 16, "annotations_directory_item"); err != nil {
		return dexRuntimeAnnotation{}, false, err
	}
	setOff := binary.LittleEndian.Uint32(d.raw[class.annotationsOff:])
	if setOff == 0 {
		return dexRuntimeAnnotation{}, false, nil
	}
	if err := rangoDex(d.raw, setOff, 4, "annotation_set_item"); err != nil {
		return dexRuntimeAnnotation{}, false, err
	}
	count := binary.LittleEndian.Uint32(d.raw[setOff:])
	if count > maxDexAnnotationElements {
		return dexRuntimeAnnotation{}, false, fmt.Errorf("annotation_set_item has %d entries", count)
	}
	if err := rangoDex(d.raw, setOff, 4+uint64(count)*4, "annotation_set_item"); err != nil {
		return dexRuntimeAnnotation{}, false, err
	}
	for i := uint32(0); i < count; i++ {
		itemOff := binary.LittleEndian.Uint32(d.raw[setOff+4+i*4:])
		if itemOff == 0 {
			return dexRuntimeAnnotation{}, false, fmt.Errorf("annotation_set_item entry %d has a null offset", i)
		}
		if err := rangoDex(d.raw, itemOff, 1, "annotation_item"); err != nil {
			return dexRuntimeAnnotation{}, false, err
		}
		visibility := d.raw[itemOff]
		annotation, _, err := d.readEncodedAnnotation(itemOff + 1)
		if err != nil {
			return dexRuntimeAnnotation{}, false, fmt.Errorf("annotation_item #%d: %w", i, err)
		}
		if visibility == wantedVisibility && annotation.typeOf == annotationDescriptor {
			return dexRuntimeAnnotation{visibility: visibility, dexEncodedAnnotation: annotation}, true, nil
		}
	}
	return dexRuntimeAnnotation{}, false, nil
}

func (d *dexFile) annotationElementDefault(annotationDescriptor, elementName string) (dexEncodedValue, bool, error) {
	annotation, found, err := d.classAnnotationWithVisibility(annotationDescriptor, anotacionAnnotationDefault, visibilidadSistema)
	if err != nil || !found {
		return dexEncodedValue{}, found, err
	}
	wrapped, found := annotation.elements[elementoValue]
	if !found || wrapped.kind != valueAnnotation || wrapped.annotation == nil || wrapped.annotation.typeOf != annotationDescriptor {
		return dexEncodedValue{}, false, fmt.Errorf("AnnotationDefault de %s no contiene la anotación anidada esperada", annotationDescriptor)
	}
	value, found := wrapped.annotation.elements[elementName]
	return value, found, nil
}

func (m *maquinaDalvik) classRuntimeAnnotation(classDescriptor, annotationDescriptor string) (dexRuntimeAnnotation, bool, error) {
	if m == nil || m.prog == nil {
		return dexRuntimeAnnotation{}, false, nil
	}
	for _, d := range dexesDelPrograma(m.prog) {
		annotation, found, err := d.classAnnotation(classDescriptor, annotationDescriptor)
		if err != nil || found {
			return annotation, found, err
		}
	}
	return dexRuntimeAnnotation{}, false, nil
}

func (m *maquinaDalvik) classRuntimeAnnotationElementDefault(annotationDescriptor, elementName string) (any, bool, error) {
	if m == nil || m.prog == nil {
		return nil, false, nil
	}
	for _, d := range dexesDelPrograma(m.prog) {
		value, found, err := d.annotationElementDefault(annotationDescriptor, elementName)
		if err != nil || found {
			if err != nil {
				return nil, false, err
			}
			return m.valorDeAnotacion(value), true, nil
		}
	}
	return nil, false, nil
}

func (m *maquinaDalvik) objetoDeAnotacion(annotation dexRuntimeAnnotation) *objetoDalvik {
	obj := &objetoDalvik{clase: annotation.typeOf, campos: map[string]any{
		"reflection.annotation": true,
	}}
	for name, value := range annotation.elements {
		obj.campos["reflection.annotation.element:"+name] = m.valorDeAnotacion(value)
	}
	return obj
}

func (m *maquinaDalvik) valorDeAnotacion(value dexEncodedValue) any {
	switch value.kind {
	case valueString:
		return cadenaObjeto(value.text)
	case valueType:
		return &objetoDalvik{clase: "Ljava/lang/Class;", campos: map[string]any{
			"Ljava/lang/Class;.$tipo": value.text,
		}}
	case valueArray:
		items := make([]any, 0, len(value.items))
		for _, item := range value.items {
			items = append(items, m.valorDeAnotacion(item))
		}
		return &arregloDalvik{tipo: "[Ljava/lang/Object;", datos: items}
	case valueAnnotation:
		if value.annotation == nil {
			return nil
		}
		return m.objetoDeAnotacion(dexRuntimeAnnotation{visibility: visibilidadRuntime,
			dexEncodedAnnotation: *value.annotation})
	case valueBool:
		return boolAInt(value.raw != 0)
	case valueByte, valueShort, valueChar, valueInt:
		bits := uint(value.width) * 8
		if value.kind == valueChar {
			return int32(value.raw)
		}
		if bits > 0 && bits < 64 {
			return int32(int64(value.raw<<(64-bits)) >> (64 - bits))
		}
		return int32(value.raw)
	case valueLong:
		bits := uint(value.width) * 8
		if bits > 0 && bits < 64 {
			return int64(value.raw<<(64-bits)) >> (64 - bits)
		}
		return int64(value.raw)
	case valueFloat:
		return float32(value.raw)
	case valueDouble:
		return float64(value.raw)
	case valueNull:
		return nil
	}
	return nil
}

func (d *dexFile) readEncodedAnnotation(at uint32) (dexEncodedAnnotation, uint32, error) {
	var annotation dexEncodedAnnotation
	typeIndex, next, err := d.uleb(at)
	if err != nil {
		return annotation, at, fmt.Errorf("annotation type: %w", err)
	}
	if err := indiceDex(typeIndex, len(d.types), "annotation type"); err != nil {
		return annotation, at, err
	}
	annotation.typeOf = d.types[typeIndex]
	count, next, err := d.uleb(next)
	if err != nil {
		return annotation, at, fmt.Errorf("annotation element count: %w", err)
	}
	if count > maxDexAnnotationElements {
		return annotation, at, fmt.Errorf("annotation has %d elements", count)
	}
	annotation.elements = make(map[string]dexEncodedValue, count)
	for i := uint32(0); i < count; i++ {
		nameIndex, afterName, err := d.uleb(next)
		if err != nil {
			return annotation, at, fmt.Errorf("annotation element #%d name: %w", i, err)
		}
		name, err := d.stringAt(nameIndex)
		if err != nil {
			return annotation, at, fmt.Errorf("annotation element #%d: %w", i, err)
		}
		value, afterValue, err := d.readEncodedAnnotationValue(afterName)
		if err != nil {
			return annotation, at, fmt.Errorf("annotation element %s: %w", name, err)
		}
		annotation.elements[name] = value
		next = afterValue
	}
	return annotation, next, nil
}

func (d *dexFile) readEncodedAnnotationValue(at uint32) (dexEncodedValue, uint32, error) {
	var value dexEncodedValue
	if err := rangoDex(d.raw, at, 1, "encoded_value"); err != nil {
		return value, at, err
	}
	header := d.raw[at]
	at++
	value.kind = header & 0x1f
	arg := header >> 5
	switch value.kind {
	case valueArray:
		if arg != 0 {
			return value, at, fmt.Errorf("VALUE_ARRAY has value_arg %d", arg)
		}
		count, next, err := d.uleb(at)
		if err != nil {
			return value, at, fmt.Errorf("array count: %w", err)
		}
		if count > maxDexAnnotationElements {
			return value, at, fmt.Errorf("array has %d elements", count)
		}
		value.items = make([]dexEncodedValue, 0, count)
		for i := uint32(0); i < count; i++ {
			item, after, err := d.readEncodedAnnotationValue(next)
			if err != nil {
				return value, at, fmt.Errorf("array element #%d: %w", i, err)
			}
			value.items = append(value.items, item)
			next = after
		}
		return value, next, nil
	case valueAnnotation:
		if arg != 0 {
			return value, at, fmt.Errorf("VALUE_ANNOTATION has value_arg %d", arg)
		}
		annotation, next, err := d.readEncodedAnnotation(at)
		if err != nil {
			return value, at, err
		}
		value.annotation = &annotation
		return value, next, nil
	case valueNull:
		if arg != 0 {
			return value, at, fmt.Errorf("VALUE_NULL has value_arg %d", arg)
		}
		return value, at, nil
	case valueBool:
		if arg > 1 {
			return value, at, fmt.Errorf("VALUE_BOOLEAN has value_arg %d", arg)
		}
		value.raw = uint64(arg)
		return value, at, nil
	}

	width := int(arg) + 1
	if width > 8 {
		return value, at, fmt.Errorf("encoded value width %d exceeds 8 bytes", width)
	}
	if err := rangoDex(d.raw, at, uint64(width), "encoded_value payload"); err != nil {
		return value, at, err
	}
	for i := 0; i < width; i++ {
		value.raw |= uint64(d.raw[at+uint32(i)]) << (8 * i)
	}
	value.width = byte(width)
	next := at + uint32(width)
	switch value.kind {
	case valueString:
		text, err := d.stringAt(uint32(value.raw))
		if err != nil {
			return value, at, err
		}
		value.text = text
	case valueType:
		if err := indiceDex(uint32(value.raw), len(d.types), "annotation class literal"); err != nil {
			return value, at, err
		}
		value.text = d.types[value.raw]
	case valueByte, valueShort, valueChar, valueInt, valueLong, valueFloat, valueDouble,
		valueMethodType, valueMethodHand, valueField, valueMethod, valueEnum:
		switch value.kind {
		case valueField, valueEnum:
			if err := indiceDex(uint32(value.raw), len(d.fields), "annotation field reference"); err != nil {
				return value, at, err
			}
			field := d.fields[value.raw]
			value.text, value.member = field.owner, field.name
		case valueMethod:
			if err := indiceDex(uint32(value.raw), len(d.methods), "annotation method reference"); err != nil {
				return value, at, err
			}
			method := d.methods[value.raw]
			value.text, value.member = method.owner, method.name
		case valueMethodType:
			if err := indiceDex(uint32(value.raw), len(d.protos), "annotation method type"); err != nil {
				return value, at, err
			}
			value.text = descDeProto(d.protos[value.raw])
		}
	default:
		return value, at, fmt.Errorf("unsupported encoded_value type %#x", value.kind)
	}
	return value, next, nil
}
