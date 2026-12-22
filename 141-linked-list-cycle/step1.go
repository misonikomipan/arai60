// @leet start
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func hasCycle(head *ListNode) bool {
	node := head
	isSeen := make(map[*ListNode]bool)
	for node != nil {
		if isSeen[node] {
			return true
		}
		isSeen[node] = true
		node = node.Next
	}
	return false
}

// @leet end
