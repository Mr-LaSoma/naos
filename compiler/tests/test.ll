define i64 @test(i64 %x) {
entry:
	ret i64 %x
}

define i64 @main() {
entry:
	%0 = alloca i64
	store i64 67, i64* %0
	%1 = load i64, i64* %0
	%2 = call i64 @test(i64 %1)
	ret i64 %2
}

