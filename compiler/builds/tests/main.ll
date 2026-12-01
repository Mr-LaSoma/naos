@x = global float zeroinitializer
@is_int = global i1 zeroinitializer
@zero_value = global i64 zeroinitializer
@llvm.global_ctors = appending global [1 x { i32, void ()*, i8* }] [{ i32, void ()*, i8* } { i32 0, void ()* @__naos_global_init, i8* null }]

define i64 @zero() {
entry:
	ret i64 0
}

define i64 @one() {
entry:
	ret i64 1
}

define i64 @same(i64 %n) {
entry:
	ret i64 %n
}

define i64 @main() {
entry:
	%0 = call i64 @one()
	%1 = call i64 @same(i64 %0)
	ret i64 %1
}

define void @__naos_global_init() {
entry:
	%0 = call i64 @zero()
	store i64 %0, i64* @zero_value
	ret void
}

