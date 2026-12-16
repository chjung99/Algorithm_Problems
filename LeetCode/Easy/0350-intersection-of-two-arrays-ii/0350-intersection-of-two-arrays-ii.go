func intersect(nums1 []int, nums2 []int) []int {
    n1 := len(nums1)
    n2 := len(nums2)

    arr := make([]int, 0)

    sort.Ints(nums1)
    sort.Ints(nums2)

    p1 := 0
    p2 := 0

    for {
        if p1 >= n1 || p2 >= n2 {
            break
        }
        if nums1[p1] == nums2[p2] {
            arr = append(arr, nums1[p1])
            p1 ++
            p2 ++
        } else if nums1[p1] > nums2[p2] {
            p2 ++
        } else {
            p1 ++
        }
    }
    
    
    return arr
}