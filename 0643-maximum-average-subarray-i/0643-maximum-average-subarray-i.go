import "fmt"

func findMaxAverage(nums []int, k int) float64 {
    curSum, bestSum := func () (int, int) {
        total := 0
        for i := range k {
            total += nums[i]
        }
        return total, total
    }()

    fmt.Println(curSum, bestSum)

    for i := k; i < len(nums); i++ {
        curSum += nums[i] - nums[i - k]
        bestSum = max(bestSum, curSum)
    }

    return float64(bestSum) / float64(k)
}