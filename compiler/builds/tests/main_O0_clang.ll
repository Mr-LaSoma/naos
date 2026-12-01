; ModuleID = '/tmp/naos-1462953671.ll'
source_filename = "/tmp/naos-1462953671.ll"
target datalayout = "e-m:e-p270:32:32-p271:32:32-p272:64:64-i64:64-i128:128-f80:128-n8:16:32:64-S128"
target triple = "x86_64-unknown-linux-gnu"

@x = global float 0.000000e+00
@is_int = global i1 false
@zero_value = global i64 0
@llvm.global_ctors = appending global [1 x { i32, ptr, ptr }] [{ i32, ptr, ptr } { i32 0, ptr @__naos_global_init, ptr null }]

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
  store i64 %0, ptr @zero_value, align 4
  ret void
}
