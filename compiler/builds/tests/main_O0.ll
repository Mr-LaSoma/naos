; ModuleID = '/tmp/naos-3589335574.ll'
source_filename = "/tmp/naos-3589335574.ll"
target datalayout = "e-m:e-p270:32:32-p271:32:32-p272:64:64-i64:64-i128:128-f80:128-n8:16:32:64-S128"
target triple = "x86_64-pc-linux-gnu"

define i64 @main() {
entry:
  %0 = add i64 6, 4
  ret i64 %0
}
