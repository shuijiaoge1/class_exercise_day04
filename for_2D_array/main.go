package main
import "fmt"
func main() {
	// 演示二维数组的遍历
	var arr3 = [2][3]int{{1, 2, 3}, {4, 5, 6}}
	// 方式1：双层 for 循环遍历
	fmt.Println("=== 双层for循环遍历 ===")
	for i := 0; i < len(arr3); i++ {
		for j := 0; j < len(arr3[i]); j++ {
			fmt.Printf("%v\t", arr3[i][j])
		}
		fmt.Println()
	}
	// 方式2：for-range 遍历二维数组
	fmt.Println("=== for-range遍历 ===")
	for i, v := range arr3 {
		for j, v2 := range v {
			fmt.Printf("arr3[%v][%v]=%v\t", i, j, v2)
		}
		fmt.Println()
	}
}
