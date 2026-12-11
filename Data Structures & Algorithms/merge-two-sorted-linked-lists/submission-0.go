/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
    // 1. Create a dummy node to anchor our new list
    dummy := &ListNode{}
    tail := dummy

    // 2. Loop while both lists still have nodes
    for list1 != nil && list2 != nil {
        if list1.Val <= list2.Val {
            tail.Next = list1
            list1 = list1.Next
        } else {
            tail.Next = list2
            list2 = list2.Next
        }
        tail = tail.Next
    }

    // 3. Attach remaining nodes from whichever list isn't empty
    if list1 != nil {
        tail.Next = list1
    } else if list2 != nil {
        tail.Next = list2
    }

    // 4. Return the head of the merged list (skipping dummy)
    return dummy.Next
}
