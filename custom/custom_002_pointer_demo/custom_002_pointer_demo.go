package custom_002_pointer_demo

import "fmt"

func PointerDemo() {
	n := 10
	fmt.Println("n := 10， n 會顯示值  :", n)
	fmt.Println("n := 10，&n 會顯示地址:", &n)
	fmt.Println("因為 n 是值類型，&n 會顯示 n 的記憶體地址")
	fmt.Println("==============")
	nPtr := &n
	fmt.Println("nPtr := &n  nPtr 會顯示地址:", nPtr)
	fmt.Println("因為 nPtr 是指標類型，nPtr 會顯示 n 的記憶體地址")
	fmt.Println("此時 nptr 型別 *int")
	fmt.Println("==============")
	fmt.Println("nPtr := &n *nPtr 會顯示值  :", *nPtr)
	fmt.Println("因為 *nPtr 是解參考，會取得 nPtr 指向地址的值")
	fmt.Println("==============")
	// n * n (multiplication)
	result := n * n
	fmt.Println("n * n:", result)

	// *nPtr * *nPtr (dereference and multiply)
	result2 := *nPtr * *nPtr
	fmt.Println("*nPtr * *nPtr:", result2)
	fmt.Println("這兩個結果是一樣的，因為 *nPtr 取得的值就是 n 的值")
	fmt.Println("==============")

	// &n * &n (invalid in Go, will not compile)
	// Uncommenting the following line will cause a compile error:
	// invalidResult := &n * &n
	// fmt.Println("&n * &n:", invalidResult)

	// Show pointer to pointer
	pp := &nPtr
	fmt.Println("pointer to nPtr")
	fmt.Println("pp := &nPtr，PP 會顯示:", pp)
	fmt.Println("因為 pp 是指標類型，pp 會顯示 nPtr 的記憶體地址")
	fmt.Println("是因為 &nPtr 的 & 取地址運算子，與 nPtr 是指標類型還是值型別無關")
	fmt.Println("此時 pp 型別 **int")
	fmt.Println("==============")
	fmt.Println("value at pp, which is nPtr")
	fmt.Println("*pp 會顯示 :", *pp)
	fmt.Println("因為 *pp 是解參考，會取得 pp 指向地址的值，也就是 nPtr")
	fmt.Println("==============")
	fmt.Println("value at address stored in nPtr")
	fmt.Println("**pp 會顯示 :", **pp)
	fmt.Println("因為 **pp 是解參考兩次，會取得 pp 指向地址的值 nPtr，再解參考 nPtr 取得 n 的值")

	fmt.Println("==============")
	fmt.Println("* 是解參考運算子，用來取得指標指向的值")
	fmt.Println("& 是取地址運算子，用來取得變數的記憶體地址")
}
