package nativegen

import (
	"bytes"
	"strings"
	"testing"
)

// zigFile generates the Zig of the module or fails the test.
func zigFile(t *testing.T, m *Module) string {
	t.Helper()
	data, err := GenerateZig(m)
	if err != nil {
		t.Fatalf("GenerateZig: %v", err)
	}
	return string(data)
}

func mustContainZig(t *testing.T, s string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(s, want) {
			t.Errorf("the generated Zig has no %q", want)
		}
	}
}

// zigTestModule is a module with one of everything the generators spell.
func zigTestModule() (*Module, *Module) {
	clock := &Module{
		Package:    "clock",
		Name:       "Clock",
		ImportPath: "example.org/clock",
		Structs:    []*Struct{{Name: "Tick", Fields: []*Field{{Name: "At", Type: &Type{Kind: Time}}}}},
		Enums:      []*Enum{{Name: "Kind", Basic: "int16", Cases: []*EnumCase{{Name: "Soft", Value: "0"}, {Name: "Hard", Value: "1"}}}},
	}
	temp := &Module{
		Package: "temp", Name: "Temp", ImportPath: "example.org/temp",
		Structs: []*Struct{{Name: "Tag", Fields: []*Field{{Name: "Key", Type: &Type{Kind: String}}}}},
	}
	feed := &Interface{Name: "Feed", ByGo: true}
	sink := &Interface{Name: "Sink"}
	m := &Module{
		Package:    "battery",
		Name:       "Battery",
		ImportPath: "example.org/battery",
		Dir:        "/app/modules/battery",
		Interfaces: []*Interface{
			sink,
			{Name: "Meter", Entry: true, MainThread: true, Closer: true, Methods: []*Method{
				{Name: "Close", Close: true},
				{Name: "Level", Result: &Type{Kind: String}, Err: true},
				{Name: "Reset"},
				{Name: "Save", Ctx: true, Result: &Type{Kind: Int, Bits: 64}, Err: true},
				{Name: "Ping", Ctx: true},
				{Name: "Trace", Ctx: true, Stream: 1, Result: &Type{Kind: Int, Bits: 64}},
				{Name: "Pulse", Stream: 1, Result: &Type{Kind: Bool}},
				{Name: "Hold", Closer: true},
				{Name: "Add", Params: []*Param{{Name: "a", Type: &Type{Kind: Int, Bits: 8}}, {Name: "b", Type: &Type{Kind: Int, Bits: 64, Unsigned: true}}, {Name: "f", Type: &Type{Kind: Float, Bits: 32}}, {Name: "g", Type: &Type{Kind: Float, Bits: 64}}, {Name: "ok", Type: &Type{Kind: Bool}}}, Result: &Type{Kind: Int, Bits: 64}},
				{Name: "Neg", Result: &Type{Kind: Int, Bits: 64, Unsigned: true}},
				{Name: "Reading"},
				{Name: "ModeOf", Result: &Type{Kind: EnumType, Name: "Mode"}},
				{Name: "OnTick", Params: []*Param{{Name: "cb", Type: &Type{Kind: Func, Params: []*Param{{Name: "v", Type: &Type{Kind: Int, Bits: 64}}}}}}},
				{Name: "Of", Params: []*Param{{Name: "i", Type: &Type{Kind: Int, Bits: 32, Unsigned: true}}, {Name: "close", Type: &Type{Kind: Bool}}, {Name: "reading", Type: &Type{Kind: Bool}}}, Result: &Type{Kind: Int, Bits: 64}},
				{Name: "Pairs", Result: &Type{Kind: Map, Elem: basics["int64"]}},
				{Name: "List", Result: &Type{Kind: Slice, Elem: basics["int64"]}},
				{Name: "Set", Params: []*Param{{Name: "plain", Type: &Type{Kind: StructType, Name: "Plain"}}}},
				{Name: "TickFrom", Params: []*Param{{Name: "t", Type: &Type{Kind: StructType, Name: "Tick", Pkg: clock}}}, Result: &Type{Kind: EnumType, Name: "Kind", Pkg: clock}},
				{Name: "TagOf", Params: []*Param{{Name: "g", Type: &Type{Kind: StructType, Name: "Tag", Pkg: temp}}}},
				{Name: "TakeEmpty", Params: []*Param{{Name: "e", Type: &Type{Kind: StructType, Name: "Empty"}}}},
				{Name: "FeedIn", Params: []*Param{{Name: "f", Type: &Type{Kind: InterfaceType, Name: "Feed", Iface: feed}}}},
				{Name: "SinkIn", Params: []*Param{{Name: "s", Type: &Type{Kind: InterfaceType, Name: "Sink", Iface: sink}}}},
				{Name: "Ask", Params: []*Param{{Name: "cb", Type: &Type{Kind: Func, Params: []*Param{{Name: "q", Type: &Type{Kind: Bool}}}, Result: &Type{Kind: Int, Bits: 64}, Err: true}}}},
				{Name: "Warn", Params: []*Param{{Name: "cb", Type: &Type{Kind: Func, Params: []*Param{{Name: "n", Type: &Type{Kind: Int, Bits: 64}}}, Err: true}}}},
				{Name: "Yield", Params: []*Param{{Name: "cb", Type: &Type{Kind: Func, Params: []*Param{{Name: "on", Type: &Type{Kind: Bool}}}, Result: &Type{Kind: Int, Bits: 64}}}}},
				{Name: "TickList", Result: &Type{Kind: Slice, Elem: &Type{Kind: StructType, Name: "Tick", Pkg: clock}}},
				{Name: "Feeds", Stream: 1, Result: &Type{Kind: InterfaceType, Name: "Feed", Iface: feed}},
				{Name: "Gauge", Ctx: true, Result: &Type{Kind: Int, Bits: 64}},
				{Name: "Takes", Params: []*Param{
					{Name: "ok", Type: &Type{Kind: Bool}},
					{Name: "n", Type: &Type{Kind: Int, Bits: 64}},
					{Name: "u", Type: &Type{Kind: Int, Bits: 64, Unsigned: true}},
					{Name: "s8", Type: &Type{Kind: Int, Bits: 8}},
					{Name: "u8", Type: &Type{Kind: Int, Bits: 8, Unsigned: true}},
					{Name: "f", Type: &Type{Kind: Float, Bits: 32}},
					{Name: "g", Type: &Type{Kind: Float, Bits: 64}},
					{Name: "s", Type: &Type{Kind: String}},
					{Name: "b", Type: &Type{Kind: Bytes}},
					{Name: "at", Type: &Type{Kind: Time}},
					{Name: "wait", Type: &Type{Kind: Duration}},
					{Name: "box", Type: &Type{Kind: Rect}},
					{Name: "buf", Type: &Type{Kind: Buffer}},
				}},
			}},
			feed,
		},
		Structs: []*Struct{
			{Name: "Plain", Fields: []*Field{
				{Name: "URL", Type: &Type{Kind: String}},
				{Name: "N", Type: &Type{Kind: Int, Bits: 64}},
				{Name: "Ready", Type: &Type{Kind: Bool}},
				{Name: "At", Type: &Type{Kind: Time}},
				{Name: "Wait", Type: &Type{Kind: Duration}},
				{Name: "Box", Type: &Type{Kind: Rect}},
				{Name: "Next", Type: &Type{Kind: Pointer, Elem: basics["int64"]}},
				{Name: "Pair", Type: &Type{Kind: Map, Elem: &Type{Kind: Time}}},
			}},
			{Name: "Empty", Fields: nil},
		},
		Enums: []*Enum{
			{Name: "Mode", String: true, Cases: []*EnumCase{{Name: "Auto", Value: "\"auto\""}, {Name: "Manual", Value: "\"manual\""}}},
			{Name: "Level", Basic: "uint8", Cases: []*EnumCase{{Name: "Low", Value: "0"}, {Name: "High", Value: "3"}}},
		},
		Errors: []*ErrorVar{{Name: "ErrNoCharge", Code: "no_charge", Doc: "no charge left"}},
	}
	feed.Methods = []*Method{
		{Name: "Pull", Ctx: true, Params: []*Param{{Name: "sink", Type: &Type{Kind: InterfaceType, Name: "Sink", Iface: &Interface{Name: "Sink", ByGo: false}}}}, Result: &Type{Kind: Int, Bits: 64}, Err: true},
		{Name: "Tell", Ctx: true, Params: []*Param{{Name: "cb", Type: &Type{Kind: Func, Params: []*Param{{Name: "x", Type: &Type{Kind: Int, Bits: 64}}}, Result: &Type{Kind: Int, Bits: 64}}}}, Result: &Type{Kind: Bool}},
		{Name: "Push", Params: []*Param{
			{Name: "ok", Type: &Type{Kind: Bool}},
			{Name: "f", Type: &Type{Kind: Float, Bits: 32}},
			{Name: "d", Type: &Type{Kind: Float, Bits: 64}},
			{Name: "n", Type: &Type{Kind: Int, Bits: 64}},
			{Name: "u", Type: &Type{Kind: Int, Bits: 64, Unsigned: true}},
			{Name: "at", Type: &Type{Kind: Time}},
			{Name: "wait", Type: &Type{Kind: Duration}},
			{Name: "box", Type: &Type{Kind: Rect}},
			{Name: "buf", Type: &Type{Kind: Buffer}},
			{Name: "snk", Type: &Type{Kind: InterfaceType, Name: "Sink", Iface: sink}},
			{Name: "xs", Type: &Type{Kind: Slice, Elem: basics["int64"]}},
			{Name: "ptr", Type: &Type{Kind: Pointer, Elem: basics["int64"]}},
		}},
		{Name: "Name"},
	}
	return m, clock
}

func TestGenerateZig(t *testing.T) {
	m, _ := zigTestModule()
	s := zigFile(t, m)

	mustContainZig(t, s,
		`const impl = @import("battery.zig");`,
		"export fn mygo_battery_init(cb: Callback, id_base: u64, malloc: Malloc, free: Free) void {",
		"export fn mygo_battery_new_Meter(obj: u64, args: ?[*]const u8, n: usize, call: u64) ?[*]u8 {",
		"export fn mygo_battery_close(",
		"export fn mygo_battery_release(",
		"export fn mygo_battery_cancel(",
		"export fn mygo_battery_next(",
		"export fn mygo_battery_resume(",
	)

	// The interface the implementation gives: a pointer and a vtable of
	// its methods.
	mustContainZig(t, s,
		"pub const Meter = struct {\n    ptr: *anyopaque,\n    vtable: *const VTable,",
		"pub fn of(pointer: anytype) Meter {",
		"deinit: ?*const fn (*anyopaque) void,",
		".deinit = if (@hasDecl(T, \"deinit\")) vt_deinit else null,",
		"checkMethod(T, \"Meter\", \"level\", fn (*T, Allocator) Error![]const u8)",
		"checkMethod(T, \"Meter\", \"reset\", fn (*T, Allocator) void)",
		"pub fn level(self: Meter, arena: Allocator) Error![]const u8",
		"pub fn reset(self: Meter, arena: Allocator) void",
		"pub fn close(self: Meter) Error!void",
		"close: *const fn (*anyopaque) Error!void,",
		"level: *const fn (*anyopaque, Allocator) Error![]const u8,",
		"pub fn add(self: Meter, arena: Allocator, a_: i8, b: u64, f: f32, g: f64, ok: bool) i64",
		"pub fn of(self: Meter, arena: Allocator, i: u32, close_: bool, reading_: bool) i64",
		"pub fn onTick(self: Meter, arena: Allocator, cb: MeterOnTickCb) void",
	)

	// The interface Go implements calls Go.
	mustContainZig(t, s,
		"pub const Feed = struct {\n    f: *GoFunc,",
		"pub fn keep(self: Feed) Feed {",
		"pub fn release(self: Feed) void {",
		"pub fn pull(self: Feed, arena: Allocator, ctx: *Context, sink: Sink) Error!i64",
		"return invokeAsync(self.f.id, arena, ctx, &w, i64, ",
		"return invokeAsync(self.f.id, arena, ctx, &w, bool, ",
		"return invoke(self.f.id, arena, &w, void, ",
		"catch @panic(\"Go failed to answer\")",
		"pub const MeterOnTickCb = struct {\n    f: *GoFunc,",
		"pub const MeterAskCb = struct {",
		"self.f.notify(&w);",
		"self.f.ask(",
	)
	if strings.Contains(s, "pub const FeedTellCb") {
		t.Error("a function type was declared for an interface Go implements")
	}

	// Structs, enums and errors of the Go side.
	mustContainZig(t, s,
		"pub const Plain = struct {",
		"    url: []const u8 = &.{},",
		"    n: i64 = 0,",
		"    ready: bool = false,",
		"    at: Time = .{},",
		"    wait: i64 = 0,",
		"    box: Rect = .{},",
		"    next: ?i64 = null,",
		"    pair: []const Entry(Time) = &.{},",
		"pub const Empty = struct {\n};",
		"pub const Mode = enum {",
		"    auto,\n    manual,",
		"pub fn value(self: Mode) []const u8",
		".auto => \"auto\",",
		"if (std.mem.eql(u8, v, \"auto\")) return .auto;",
		"pub const Level = enum(u8) {",
		"    low = 0,",
		"pub fn value(self: Level) i64",
		"return @intFromEnum(self);",
		"if (v == 0) return .low;",
		"pub const Error = error{ NoCharge, Unsupported, Closed, Canceled, Go, Other, OutOfMemory };",
		"error.NoCharge => \"no_charge\",",
		"if (std.mem.eql(u8, code, \"no_charge\")) return error.NoCharge;",
	)

	// The foreign module's types, in its namespace.
	mustContainZig(t, s,
		"pub const clock = struct {",
		"    pub const Tick = struct {",
		"    pub const Kind = enum(i16) {",
		"pub const temp = struct {",
		"    pub const Tag = struct {",
		"    w.count(v.len);\n    for (v) |x| {\n        w.int(@intCast(x));",
	)

	// The encoders of the composite types used.
	mustContainZig(t, s,
		"fn enc_slice_int64(w: *Writer, v: []const i64) void {",
		"fn dec_slice_int64(r: *Reader) Error![]const i64 {",
		"fn enc_map_int64(w: *Writer, v: []const Entry(i64)) void {",
		"fn dec_map_int64(r: *Reader) Error![]const Entry(i64) {",
		"fn enc_Clock_Tick(w: *Writer, v: clock.Tick) void {",
		"fn dec_Clock_Tick(r: *Reader) Error!clock.Tick {",
		"fn enc_Clock_Kind(w: *Writer, v: clock.Kind) void {",
		"w.int(v.value());",
		"fn enc_Plain(w: *Writer, v: Plain) void {",
		"fn dec_Plain(r: *Reader) Error!Plain {",
		"fn enc_Mode(w: *Writer, v: Mode) void {",
		"w.string(v.value());",
		"fn dec_Mode(r: *Reader) Error!Mode {",
		"return Mode.fromValue(try r.string()) orelse error.Go;",
		"fn enc_ptr_int64(w: *Writer, v: ?i64) void {",
		"if (!try r.boolean()) return null;",
		"fn enc_map_time(w: *Writer, v: []const Entry(Time)) void {",
		"    _ = v;\n    w.boolean(false);",
		"    _ = try r.boolean();\n    return .{};",
	)

	// The functions Go calls: a factory, the close, sync, async, stream
	// and direct entries.
	mustContainZig(t, s,
		"const v: Meter = try impl.makeMeter();",
		"w.uint(try retain(.{ .Meter = v }));",
		"export fn mygo_battery_Meter_Level(obj: u64, args: ?[*]const u8, n: usize, call: u64) ?[*]u8 {",
		"return run(obj, args, n, struct {",
		"const o = try objMeter(h);",
		"const r = try o.level(arena);",
		"export fn mygo_battery_Meter_Reset_direct(",
		"o.reset(state.allocator());\n    return 0;",
		"export fn mygo_battery_Meter_Save(",
		"return start(call, obj, args, n, struct {",
		"const r = try o.save(arena, ctx);",
		"export fn mygo_battery_Meter_Ping(",
		"_ = o.ping(arena, ctx);",
		"export fn mygo_battery_Meter_Trace(",
		"return stream(i64, call, obj, args, n, struct {",
		"export fn mygo_battery_Meter_Pulse(",
		"_ = ctx;",
		"export fn mygo_battery_Meter_Hold(",
		"w.uint(try retain(.{ .Closer = r }));",
		"export fn mygo_battery_Meter_Add_direct(obj: u64",
		"export fn mygo_battery_Meter_Neg_direct(obj: u64) u64 {",
		"return @as(u64, o.neg(state.allocator()));",
		"export fn mygo_battery_Meter_Of_direct(obj: u64",
		"o.of(state.allocator(), @as(u32, @truncate(p0)), p1 != 0, p2 != 0)",
		"export fn mygo_battery_Meter_Set(obj: u64",
		"const p0 = try dec_Plain(a);",
		"_ = w;\n            o.set(arena, p0);",
		"export fn mygo_battery_Meter_FeedIn(obj: u64",
		"const f0: Feed = .{ .f = try GoFunc.new(p0) };",
		"export fn mygo_battery_Meter_SinkIn(obj: u64",
		"try objSink(p0)",
		"export fn mygo_battery_Meter_TakeEmpty(obj: u64",
		"try dec_Empty(a)",
		"export fn mygo_battery_Meter_OnTick(obj: u64",
		"const f0: MeterOnTickCb = .{ .f = try GoFunc.new(p0) };",
		"defer f0.release();",
		"export fn mygo_battery_Meter_TickFrom(obj: u64",
		"try dec_Clock_Tick(a)",
		"export fn mygo_battery_Meter_Feeds(",
		"w.uint(retain(.{ .Feed = v }) catch 0);",
		"export fn mygo_battery_Meter_Gauge(",
		"const r = o.gauge(arena, ctx);",
		"pub fn call(self: MeterWarnCb, p0: i64) Error!void {",
		"pub const MeterYieldCb = struct {",
		"self.f.ask(arena, &w, i64, ",
		"fn enc_slice_Clock_Tick(w: *Writer, v: []const clock.Tick) void {",
		"self.f.ask(std.heap.c_allocator",
		"export fn mygo_battery_Meter_Takes(obj: u64",
		"const p0 = try a.boolean();",
		"const p1 = try a.int();",
		"const p2 = try a.uint();",
		"@as(i8, @truncate(try a.int()))",
		"@as(u8, @truncate(try a.uint()))",
		"@as(f32, @floatCast(try a.float()))",
		"const p6 = try a.float();",
		"try a.string()",
		"try a.time()",
		"try a.rect()",
		"try a.buffer()",
		"(&w).boolean(ok);",
		"(&w).float(@floatCast(f));",
		"(&w).float(d);",
		"(&w).int(@intCast(n));",
		"(&w).uint(@intCast(u));",
		"(&w).time(at);",
		"(&w).int(wait);",
		"(&w).rect(box);",
		"(&w).buffer(buf);",
		"(&w).uint(try retain(.{ .Sink = snk }));",
		"enc_slice_int64((&w), xs);",
		"enc_ptr_int64((&w), ptr);",
	)

	// The direct method marshals its numbers through registers.
	mustContainZig(t, s,
		"const o = objMeter(obj) catch return 0;",
		"var state = std.heap.ArenaAllocator.init(allocator);",
		"p0: u64, p1: u64, p2: u64, p3: u64, p4: u64",
		"@as(i8, @truncate(@as(i64, @bitCast(p0))))",
		"@as(u64, @truncate(p1))",
		"@as(f32, @floatCast(@as(f64, @bitCast(p2))))",
		"@as(f64, @bitCast(p3))",
		"p4 != 0",
		"return @bitCast(@as(i64, ",
	)

	// The objects Go holds, by handle.
	mustContainZig(t, s,
		"const Obj = union(enum) {\n    Sink: Sink,\n    Meter: Meter,\n    Closer: Closer,",
		".Meter => |v| try v.close(),",
		".Closer => |v| try v.close(),",
		"fn objMeter(h: u64) Error!Meter {",
		"fn deinit(o: Obj) void {",
		"inline else => |v| if (v.vtable.deinit) |d| d(v.ptr),",
	)
	if strings.Index(s, "pub const clock") > strings.Index(s, "pub const temp") {
		t.Error("the foreign namespaces are not sorted")
	}
}

// A method of nothing but numbers becomes a direct call; any other kind
// does not.
func TestGenerateZigDirect(t *testing.T) {
	m, _ := zigTestModule()
	for _, it := range m.Interfaces {
		if it.Name == "Meter" {
			it.Methods = []*Method{
				{Name: "Half", Params: []*Param{{Name: "x", Type: &Type{Kind: Float, Bits: 32}}}, Result: &Type{Kind: Float, Bits: 32}},
				{Name: "Whole", Params: []*Param{{Name: "x", Type: &Type{Kind: Int, Bits: 64, Unsigned: true}}}, Result: &Type{Kind: Float, Bits: 64}},
				{Name: "Okay", Result: &Type{Kind: Bool}},
				{Name: "None"},
				{Name: "TooMany", Params: func() []*Param {
					var ps []*Param
					for range 16 {
						ps = append(ps, &Param{Name: "p", Type: &Type{Kind: Int, Bits: 64}})
					}
					return ps
				}(), Result: &Type{Kind: Int, Bits: 64}},
				{Name: "Word", Params: []*Param{{Name: "s", Type: &Type{Kind: String}}}, Result: &Type{Kind: Int, Bits: 64}},
				{Name: "Main", Params: []*Param{{Name: "x", Type: &Type{Kind: Int, Bits: 64}}}, Result: &Type{Kind: Int, Bits: 64}, MainThread: true},
			}
		}
	}
	s := zigFile(t, m)
	mustContainZig(t, s,
		"export fn mygo_battery_Meter_Half_direct(",
		"return @bitCast(@as(f64, o.half(state.allocator(), @as(f32, @floatCast(@as(f64, @bitCast(p0)))))));",
		"export fn mygo_battery_Meter_Whole_direct(",
		"return @bitCast(o.whole(state.allocator(), @as(u64, @truncate(p0))));",
		"export fn mygo_battery_Meter_Okay_direct(",
		"return @intFromBool(o.okay(state.allocator()));",
		"export fn mygo_battery_Meter_None_direct(",
		"    o.none(state.allocator());\n    return 0;",
	)
	for _, absent := range []string{"TooMany_direct", "Word_direct", "Main_direct"} {
		if strings.Contains(s, absent) {
			t.Errorf("a method that is not only numbers became %s", absent)
		}
	}
}

// A module that declares no errors still spells a code map.
func TestGenerateZigNoErrors(t *testing.T) {
	m := &Module{
		Package: "min", Name: "Min",
		Interfaces: []*Interface{{Name: "Point", Entry: true, Methods: []*Method{
			{Name: "At", Result: &Type{Kind: Int, Bits: 64}},
		}}},
	}
	s := zigFile(t, m)
	mustContainZig(t, s,
		"pub const Error = error{ Unsupported, Closed, Canceled, Go, Other, OutOfMemory };",
		"    _ = code;",
		"export fn mygo_min_new_Point(",
	)
}

// A non-portable type fails the whole generation.
func TestGenerateZigPortable(t *testing.T) {
	m := &Module{
		Package: "battery", Name: "Battery",
		Interfaces: []*Interface{{Name: "Meter", Methods: []*Method{
			{Name: "See", Result: &Type{Kind: Texture}},
		}}},
	}
	if _, err := GenerateZig(m); err == nil {
		t.Error("a texture passed the Zig generator's portability check")
	}
}

// The stub says each method is unsupported, as an implementation to fill
// in; the interface's factory makes one of it.
func TestStubZig(t *testing.T) {
	m, _ := zigTestModule()
	s := string(stubZig(m))
	mustContainZig(t, s,
		"const mygo = @import(\"mygo.zig\");",
		"pub fn makeMeter() mygo.Error!mygo.Meter {",
		"const NativeMeter = struct {",
		"pub fn deinit(self: *NativeMeter) void {",
		"mygo.allocator.destroy(self);",
		"pub fn level(self: *NativeMeter, arena: mygo.Allocator) mygo.Error![]const u8 {",
		"@panic(\"Meter.Pairs is not implemented\");",
		"return error.Unsupported;",
		"pub fn reset(self: *NativeMeter, arena: mygo.Allocator) void {",
		"pub fn hold(self: *NativeMeter, arena: mygo.Allocator) mygo.Error!mygo.Closer {",
		"pub fn close(self: *NativeMeter) mygo.Error!void {",
		"pub fn onTick(self: *NativeMeter, arena: mygo.Allocator, cb: mygo.MeterOnTickCb) void {",
		"_ = cb;",
	)
	if strings.Contains(s, "NativeFeed") {
		t.Error("the Zig stub implements an interface Go implements")
	}
}

// qualify names the declarations of mygo.zig in a type's spelling.
func TestZigQualify(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"Error!void", "mygo.Error!void"},
		{"Error!Iterator(i64)", "mygo.Error!mygo.Iterator(i64)"},
		{"i64", "i64"},
		{"[]const u8", "[]const u8"},
		{"mygo.Error", "mygo.mygo.Error"},
		{"Close", "mygo.Close"},
	} {
		if got := qualify(c.in); got != c.want {
			t.Errorf("qualify(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// A Zig keyword or a primitive name becomes a quoted declaration.
func TestZigNames(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"error", `@"error"`},
		{"u64", `@"u64"`},
		{"add", "add"},
		{"u8x", "u8x"},
	} {
		if got := zigName(c.in); got != c.want {
			t.Errorf("zigName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := zigField("MyField"); got != "my_field" {
		t.Errorf("zigField = %q", got)
	}
	if got := zigMethod("MyMethod"); got != "myMethod" {
		t.Errorf("zigMethod = %q", got)
	}
	for _, c := range []struct{ in, want string }{
		{"arena", "arena_"},
		{"detail_x", "detail_x_"},
		{"obj", "obj_"},
		{"o", "o_"},
		{"n", "n"},
	} {
		if got := zigParam(c.in); got != c.want {
			t.Errorf("zigParam(%q) = %q, want %q", c.in, got, c.want)
		}
	}

	// A parameter that shadows a declaration or a method of the module
	// takes a trailing underscore.
	m, _ := zigTestModule()
	g := &zigGen{m: m, b: &bytes.Buffer{}, w: newWire(m)}
	for _, c := range []struct{ in, want string }{
		{"deinit", "deinit_"},
		{"of", "of_"},
		{"close", "close_"},
		{"next", "next_"},
		{"level", "level_"},
		{"weight", "weight"},
	} {
		if got := g.param(c.in); got != c.want {
			t.Errorf("param(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := funcType(&Interface{Name: "Meter"}, &Method{Name: "OnTick"}, &Param{Name: "cb"}); got != "MeterOnTickCb" {
		t.Errorf("funcType = %q", got)
	}
}

// The spelling of the field defaults a struct's fields take.
func TestZigDefault(t *testing.T) {
	m := &Module{Package: "battery"}
	for _, c := range []struct {
		kind Kind
		want string
	}{
		{Bool, " = false"},
		{Int, " = 0"},
		{Float, " = 0"},
		{Duration, " = 0"},
		{String, " = &.{}"},
		{Bytes, " = &.{}"},
		{Slice, " = &.{}"},
		{Map, " = &.{}"},
		{Pointer, " = null"},
		{Time, " = .{}"},
		{Rect, " = .{}"},
		{StructType, ""},
		{EnumType, ""},
		{Buffer, ""},
		{InterfaceType, ""},
		{Func, ""},
	} {
		if got := zigDefault(ref{&Type{Kind: c.kind}, m}); got != c.want {
			t.Errorf("zigDefault(kind %d) = %q, want %q", c.kind, got, c.want)
		}
	}
}
