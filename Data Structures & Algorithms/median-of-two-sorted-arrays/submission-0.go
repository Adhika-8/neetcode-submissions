func findMedianSortedArrays(arr1 []int, arr2 []int) float64 {
   combined := append(arr1, arr2...)
   sort.Ints(combined)

    n := len(combined)
    m1 := (n - 1) / 2
    m2 := n / 2


     if n%2 != 0 {
      return float64(combined[m1])
    }
   return float64(combined[m1]+combined[m2]) / 2

}
