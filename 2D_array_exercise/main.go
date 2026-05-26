package main
import (
	"fmt"
)
func main() {
	/*
	定义二维数组，用于保存三个班，每个班五名同学成绩，
	并求出每个班级平均分、以及所有班级平均分
	*/
	// 1. 定义一个二维数组
	var scores [3][5]float64
	// 2. 循环输入成绩
	for i := 0; i < len(scores); i++ {
		for j := 0; j < len(scores[i]); j++ {
			fmt.Printf("请输入第%d班的第%d个学生的成绩\n", i+1, j+1)
			fmt.Scanln(&scores[i][j])
		}
	}
	// 3. 遍历成绩并统计平均分
	totalSum := 0.0 // 定义变量，累计所有班级的总分
	for i := 0; i < len(scores); i++ {
		sum := 0.0 // 定义变量，累计每个班级的总分
		for j := 0; j < len(scores[i]); j++ {
			sum += scores[i][j]
		}
		totalSum += sum
		avg := sum / float64(len(scores[i]))
		fmt.Printf("第%d班级的总分为%.2f，平均分为%.2f\n", i+1, sum, avg)
	}
	// 所有班级的总分和平均分
	totalAvg := totalSum / 15
	fmt.Printf("所有班级的总分为%.2f，所有班级平均分为%.2f\n", totalSum, totalAvg)
}
