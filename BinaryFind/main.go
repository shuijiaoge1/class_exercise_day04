package main
import (
	"fmt"
)
// 二分查找函数（递归实现）
func BinaryFind(arr *[6]int, leftIndex int, rightIndex int, findVal int) {
	// 递归终止条件：左边界超过右边界，说明找不到
	if leftIndex > rightIndex {
		fmt.Println("找不到")
		return
	}
	// 计算中间下标
	middle := (leftIndex + rightIndex) / 2
	if (*arr)[middle] > findVal {
		// 目标值在左半部分，递归查找左区间
		BinaryFind(arr, leftIndex, middle-1, findVal)
	} else if (*arr)[middle] < findVal {
		// 目标值在右半部分，递归查找右区间
		BinaryFind(arr, middle+1, rightIndex, findVal)
	} else {
		// 找到目标值，输出下标
		fmt.Printf("找到了，下标为%v\n", middle)
	}
}
func main() {
	// 定义一个有序数组（必须从小到大排序）
	arr := [6]int{1, 8, 10, 89, 1000, 1234}

	// 测试用例：查找 -6（不存在的值）
	BinaryFind(&arr, 0, len(arr)-1, -6)
fmt.Println("==========")
	// 再测试几个值
	BinaryFind(&arr, 0, len(arr)-1, 10)
	fmt.Println("==========")
	BinaryFind(&arr, 0, len(arr)-1, 1234)
}
