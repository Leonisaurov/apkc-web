// Vinculación pequeña a GTK 3 mediante ABI nativa. No usa navegador ni servidor.
package main

import (
	"fmt"
	"github.com/ebitengine/purego"
	"unsafe"
)

type widget = uintptr

var eventBoxNew func() widget
var fixedMove func(widget, widget, int32, int32)
var scrollVAdjustment func(widget) uintptr
var adjustmentGet func(uintptr) float64
var adjustmentSet func(uintptr, float64)
var boxPackEnd func(widget, widget, int32, int32, uint32)
var textViewNew func() widget
var textViewBuffer func(widget) widget
var textBufferSet func(widget, string, int32)
var textViewEditable func(widget, int32)
var textViewMonospace func(widget, int32)
var textViewWrap func(widget, int32)
var windowPresent func(widget)
var windowFullscreen, windowUnfullscreen func(widget)
var radioNew func(uintptr, string) widget
var radioGroup func(widget) uintptr
var refSink func(widget) widget
var radioSentinel = map[widget]widget{}
var toggleNew func(string) widget
var switchNew func() widget
var switchSet func(widget, int32)
var switchGet func(widget) int32
var dragDestSet func(widget, int32, uintptr, int32, int32)
var dragDestURIs func(widget)
var selectionData func(uintptr, *int32) *byte
var dragFinish func(uintptr, int32, int32, uint32)
var overlayNew func() widget
var overlayAdd func(widget, widget)
var overlayPass func(widget, widget, int32)
var eventBoxAbove func(widget, int32)
var gestureDragNew func(widget) uintptr
var gestureSetButton func(uintptr, uint32)
var controllerPhase func(uintptr, int32)
var widgetEvents func(widget, int32)
var widgetCanFocus func(widget, int32)
var eventKeyval func(uintptr, *uint32) int32
var eventState func(uintptr, *uint32) int32
var widgetGetAllocation func(widget, *gtkAllocation)
var widgetTranslate func(widget, widget, int32, int32, *int32, *int32) int32
var styleProvider func(uintptr, uintptr, uint32)
var labelYAlign func(widget, float32)
var labelLineWrapMode func(widget, int32)
var labelMaxWidth func(widget, int32)
var widgetTooltip func(widget, string)

type gtkAllocation struct{ X, Y, Width, Height int32 }

var (
	initCheck            func(uintptr, uintptr) int32
	mainLoop, mainQuit   func()
	windowNew            func(int32) widget
	windowTitle          func(widget, string)
	windowSize           func(widget, int32, int32)
	windowResize         func(widget, int32, int32)
	windowGetSize        func(widget, *int32, *int32)
	windowModal          func(widget, int32)
	windowTransient      func(widget, widget)
	windowPosition       func(widget, int32)
	windowFocus          func(widget, widget)
	boxNew               func(int32, int32) widget
	boxPack              func(widget, widget, int32, int32, uint32)
	fixedNew             func() widget
	fixedPut             func(widget, widget, int32, int32)
	containerAdd         func(widget, widget)
	borderWidth          func(widget, uint32)
	labelNew             func(string) widget
	labelText            func(widget, string)
	labelXAlign          func(widget, float32)
	labelWrap            func(widget, int32)
	labelEllipsize       func(widget, int32)
	labelLines           func(widget, int32)
	buttonNew            func() widget
	buttonLabel          func(string) widget
	entryNew             func() widget
	entryText            func(widget, string)
	entryGet             func(widget) string
	entryHint            func(widget, string)
	entryMax             func(widget, int32)
	entryPosition        func(widget, int32)
	entryGetPosition     func(widget) int32
	entryWidth           func(widget, int32)
	imageNew             func(uintptr) widget
	pixbufFile           func(string, int32, int32, int32, uintptr) uintptr
	unref                func(widget)
	free                 func(*byte)
	scrolledNew          func(uintptr, uintptr) widget
	scrolledPolicy       func(widget, int32, int32)
	widgetSize           func(widget, int32, int32)
	widgetShowAll        func(widget)
	widgetHide           func(widget)
	widgetDestroy        func(widget)
	widgetSensitive      func(widget, int32)
	widgetName           func(widget, string)
	widgetStyle          func(widget) uintptr
	styleClass           func(uintptr, string)
	widgetHAlign         func(widget, int32)
	widgetVAlign         func(widget, int32)
	widgetFocus          func(widget)
	widgetHasFocus       func(widget) int32
	checkNew             func(string) widget
	checkActive          func(widget, int32)
	checkGet             func(widget) int32
	dialogNew            func() widget
	dialogContent        func(widget) widget
	dialogButtonNew      func(widget, string, int32) widget
	dialogRun            func(widget) int32
	dialogResponse       func(widget, int32)
	nativeChooserNew     func(string, widget, int32, string, string) widget
	nativeRun            func(widget) int32
	nativeDestroy        func(widget)
	chooserFilename      func(widget) *byte
	chooserCurrentName   func(widget, string)
	chooserOverwrite     func(widget, int32)
	chooserFilterNew     func() widget
	chooserFilterPattern func(widget, string)
	chooserFilterName    func(widget, string)
	chooserAddFilter     func(widget, widget)
	cssNew               func() uintptr
	cssLoad              func(uintptr, string, uintptr, uintptr) int32
	screenDefault        func() uintptr
	cssAdd               func(uintptr, uintptr, uint32)
	signalConnect        func(widget, string, uintptr, uintptr, uintptr, int32) uint64
	idleAdd              func(uintptr, uintptr) uint32
	timeoutAdd           func(uint32, uintptr, uintptr) uint32
)

func setupGTK() error {
	h, e := purego.Dlopen("libgtk-3.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if e != nil {
		return fmt.Errorf("GTK 3 no disponible: %w", e)
	}
	var programName, programClass, applicationName, defaultIconName func(string)
	bindings := map[string]any{
		"g_set_prgname": &programName, "g_set_application_name": &applicationName, "gdk_set_program_class": &programClass, "gtk_window_set_default_icon_name": &defaultIconName,
		"gtk_event_box_new": &eventBoxNew, "gtk_scrolled_window_get_vadjustment": &scrollVAdjustment, "gtk_adjustment_get_value": &adjustmentGet, "gtk_adjustment_set_value": &adjustmentSet, "gtk_box_pack_end": &boxPackEnd, "gtk_text_view_new": &textViewNew, "gtk_text_view_get_buffer": &textViewBuffer, "gtk_text_buffer_set_text": &textBufferSet, "gtk_text_view_set_editable": &textViewEditable, "gtk_text_view_set_monospace": &textViewMonospace, "gtk_text_view_set_wrap_mode": &textViewWrap, "gtk_window_present": &windowPresent, "gtk_window_fullscreen": &windowFullscreen, "gtk_window_unfullscreen": &windowUnfullscreen, "gtk_radio_button_new_with_label": &radioNew, "gtk_radio_button_get_group": &radioGroup, "g_object_ref_sink": &refSink, "gtk_toggle_button_new_with_label": &toggleNew, "gtk_switch_new": &switchNew, "gtk_switch_set_active": &switchSet, "gtk_switch_get_active": &switchGet, "gtk_drag_dest_set": &dragDestSet, "gtk_drag_dest_add_uri_targets": &dragDestURIs, "gtk_selection_data_get_data_with_length": &selectionData, "gtk_drag_finish": &dragFinish, "gtk_event_box_set_above_child": &eventBoxAbove, "gtk_gesture_drag_new": &gestureDragNew, "gtk_gesture_single_set_button": &gestureSetButton, "gtk_event_controller_set_propagation_phase": &controllerPhase, "gtk_overlay_new": &overlayNew, "gtk_overlay_add_overlay": &overlayAdd, "gtk_overlay_set_overlay_pass_through": &overlayPass, "gtk_widget_add_events": &widgetEvents, "gtk_widget_set_can_focus": &widgetCanFocus, "gdk_event_get_keyval": &eventKeyval, "gdk_event_get_state": &eventState, "gtk_widget_get_allocation": &widgetGetAllocation, "gtk_widget_translate_coordinates": &widgetTranslate, "gtk_style_context_add_provider": &styleProvider, "gtk_label_set_yalign": &labelYAlign, "gtk_label_set_line_wrap_mode": &labelLineWrapMode, "gtk_fixed_move": &fixedMove, "gtk_init_check": &initCheck, "gtk_main": &mainLoop, "gtk_main_quit": &mainQuit,
		"gtk_window_new": &windowNew, "gtk_window_set_title": &windowTitle, "gtk_window_set_default_size": &windowSize, "gtk_window_resize": &windowResize, "gtk_window_get_size": &windowGetSize, "gtk_window_set_modal": &windowModal, "gtk_window_set_transient_for": &windowTransient, "gtk_window_set_position": &windowPosition, "gtk_window_set_focus": &windowFocus,
		"gtk_box_new": &boxNew, "gtk_box_pack_start": &boxPack, "gtk_fixed_new": &fixedNew, "gtk_fixed_put": &fixedPut, "gtk_container_add": &containerAdd, "gtk_container_set_border_width": &borderWidth,
		"gtk_label_new": &labelNew, "gtk_label_set_text": &labelText, "gtk_label_set_xalign": &labelXAlign, "gtk_label_set_line_wrap": &labelWrap, "gtk_label_set_ellipsize": &labelEllipsize, "gtk_label_set_lines": &labelLines, "gtk_label_set_max_width_chars": &labelMaxWidth, "gtk_widget_set_tooltip_text": &widgetTooltip,
		"gtk_button_new": &buttonNew, "gtk_button_new_with_label": &buttonLabel, "gtk_entry_new": &entryNew, "gtk_entry_set_text": &entryText, "gtk_entry_get_text": &entryGet, "gtk_entry_set_placeholder_text": &entryHint, "gtk_entry_set_max_length": &entryMax, "gtk_editable_set_position": &entryPosition, "gtk_editable_get_position": &entryGetPosition, "gtk_entry_set_width_chars": &entryWidth,
		"gtk_image_new_from_pixbuf": &imageNew, "gdk_pixbuf_new_from_file_at_scale": &pixbufFile, "g_object_unref": &unref, "g_free": &free,
		"gtk_scrolled_window_new": &scrolledNew, "gtk_scrolled_window_set_policy": &scrolledPolicy, "gtk_widget_set_size_request": &widgetSize, "gtk_widget_show_all": &widgetShowAll, "gtk_widget_hide": &widgetHide, "gtk_widget_destroy": &widgetDestroy, "gtk_widget_set_sensitive": &widgetSensitive, "gtk_widget_set_name": &widgetName, "gtk_widget_get_style_context": &widgetStyle, "gtk_style_context_add_class": &styleClass, "gtk_widget_set_halign": &widgetHAlign, "gtk_widget_set_valign": &widgetVAlign, "gtk_widget_grab_focus": &widgetFocus, "gtk_widget_has_focus": &widgetHasFocus,
		"gtk_check_button_new_with_label": &checkNew, "gtk_toggle_button_set_active": &checkActive, "gtk_toggle_button_get_active": &checkGet,
		"gtk_dialog_new": &dialogNew, "gtk_dialog_get_content_area": &dialogContent, "gtk_dialog_add_button": &dialogButtonNew, "gtk_dialog_run": &dialogRun, "gtk_dialog_response": &dialogResponse,
		"gtk_file_chooser_native_new": &nativeChooserNew, "gtk_native_dialog_run": &nativeRun, "gtk_native_dialog_destroy": &nativeDestroy, "gtk_file_chooser_get_filename": &chooserFilename, "gtk_file_chooser_set_current_name": &chooserCurrentName, "gtk_file_chooser_set_do_overwrite_confirmation": &chooserOverwrite,
		"gtk_file_filter_new": &chooserFilterNew, "gtk_file_filter_add_pattern": &chooserFilterPattern, "gtk_file_filter_set_name": &chooserFilterName, "gtk_file_chooser_add_filter": &chooserAddFilter,
		"gtk_css_provider_new": &cssNew, "gtk_css_provider_load_from_data": &cssLoad, "gdk_screen_get_default": &screenDefault, "gtk_style_context_add_provider_for_screen": &cssAdd, "g_signal_connect_data": &signalConnect, "g_idle_add": &idleAdd, "g_timeout_add": &timeoutAdd,
	}
	for name, target := range bindings {
		purego.RegisterLibFunc(target, h, name)
	}
	setupDrawing(h)
	// GNOME/Wayland uses the application/desktop basename; retain the existing
	// X11 WM_CLASS for already-installed launchers and updates.
	programName("apkc-emulator")
	applicationName("APKC Emulator")
	if initCheck(0, 0) == 0 {
		return fmt.Errorf("sin pantalla X11/Wayland para GTK")
	}
	programClass("apkc-gtk")
	defaultIconName("apkc-emulator")
	return nil
}
func cString(p *byte) string {
	if p == nil {
		return ""
	}
	// GTK devuelve una cadena poseída por el llamador para get_filename.
	b := make([]byte, 0, 128)
	for i := uintptr(0); i < 1<<20; i++ {
		v := *(*byte)(unsafe.Add(unsafe.Pointer(p), i))
		if v == 0 {
			break
		}
		b = append(b, v)
	}
	return string(b)
}
func pick(parent widget, save bool, name string) string {
	action := int32(0)
	title := "Importar APK o AAB"
	accept := "Instalar"
	if save {
		action = 1
		title = "Guardar archivo ofrecido por el guest"
		accept = "Guardar"
	}
	d := nativeChooserNew(title, parent, action, accept, "Cancelar")
	defer func() { nativeDestroy(d); unref(d) }()
	if save {
		chooserCurrentName(d, name)
		chooserOverwrite(d, 1)
	} else {
		filter := chooserFilterNew()
		chooserFilterName(filter, "Paquetes APK/AAB")
		chooserFilterPattern(filter, "*.apk")
		chooserFilterPattern(filter, "*.aab")
		chooserAddFilter(d, filter)
	}
	if nativeRun(d) != -3 {
		return ""
	}
	p := chooserFilename(d)
	if p == nil {
		return ""
	}
	defer free(p)
	return cString(p)
}

// Se registran trampolines una sola vez. El mapa Go se libera al destruir controles.
var callbacks = map[uintptr]func(widget){}
var destroyIDs = map[widget][]uintptr{}
var nextID uintptr
var clickCallback, cleanupCallback, idleCallback, timerCallback, handledCallback, allocationCallback uintptr
var timerFunc func()
var tasks []func()
var idleQueued bool

func initSignals() {
	clickCallback = purego.NewCallback(func(w, d uintptr) {
		if f := callbacks[d]; f != nil {
			f(w)
		}
	})
	allocationCallback = purego.NewCallback(func(w, event, d uintptr) {
		if f := callbacks[d]; f != nil {
			f(w)
		}
	})
	handledCallback = purego.NewCallback(func(w, event, d uintptr) int32 {
		if f := callbacks[d]; f != nil {
			f(w)
		}
		return 1
	})
	cleanupCallback = purego.NewCallback(func(w, d uintptr) {
		for _, id := range destroyIDs[w] {
			delete(callbacks, id)
		}
		delete(destroyIDs, w)
		delete(drawFns, w)
		cleanupGesture(w)
		if hidden := radioSentinel[w]; hidden != 0 {
			delete(radioSentinel, w)
			widgetDestroy(hidden)
			unref(hidden)
		}
	})
	idleCallback = purego.NewCallback(func(_ uintptr) int32 {
		idleQueued = false
		q := tasks
		tasks = nil
		for _, f := range q {
			f()
		}
		return 0
	})
	initDrawingSignals()
	initGestureSignals()
	timerCallback = purego.NewCallback(func(_ uintptr) int32 {
		if timerFunc != nil {
			timerFunc()
		}
		return 1
	})
}
func connect(w widget, signal string, f func(widget)) { connectWith(w, signal, f, clickCallback) }
func connectHandled(w widget, signal string, f func(widget)) {
	connectWith(w, signal, f, handledCallback)
}
func connectWith(w widget, signal string, f func(widget), trampoline uintptr) {
	nextID++
	id := nextID
	callbacks[id] = f
	if signal == "destroy" {
		// Destroy handlers must execute before cleanup erases their callback.
		signalConnect(w, signal, trampoline, id, 0, 0)
	}
	if _, ok := destroyIDs[w]; !ok {
		signalConnect(w, "destroy", cleanupCallback, 0, 0, 0)
	}
	destroyIDs[w] = append(destroyIDs[w], id)
	if signal != "destroy" {
		signalConnect(w, signal, trampoline, id, 0, 0)
	}
}
func later(f func()) {
	tasks = append(tasks, f)
	if !idleQueued {
		idleQueued = true
		idleAdd(idleCallback, 0)
	}
}
func style(w widget, class string) { styleClass(widgetStyle(w), class) }
func box(vertical bool, spacing int32) widget {
	axis := int32(0)
	if vertical {
		axis = 1
	}
	return boxNew(axis, spacing)
}
func pack(parent, child widget, expand bool) {
	ex := int32(0)
	if expand {
		ex = 1
	}
	boxPack(parent, child, ex, ex, 0)
}
func label(s string) widget { w := labelNew(s); labelXAlign(w, 0); labelWrap(w, 1); return w }
func button(s string, f func()) widget {
	w := buttonLabel(s)
	connect(w, "clicked", func(widget) { later(f) })
	return w
}
