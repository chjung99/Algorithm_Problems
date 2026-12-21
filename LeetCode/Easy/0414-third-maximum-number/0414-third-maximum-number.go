func thirdMax(nums []int) int {
    var first, second, third int
    first = nums[0]
    for _, num := range nums {
        if num > first {
            first = num
        }
    }

    second = first
    for _, num := range nums {
        if second == first && num != first {
            second = num
        }
        if num > second && num < first {
            second = num
        }
    }

    third = second
    for _, num := range nums {
        if third == second && num != first && num != second {
            third = num
        }
        if num > third && num < first && num < second{
            third = num
        }
    }
    if third == second {
        return first
    }
    return third
}