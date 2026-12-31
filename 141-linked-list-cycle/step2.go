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
	seen := make(map[*ListNode]struct{})
	for node != nil {
		if _, exists := seen[node]; exists {
			return true
		}
		seen[node] = struct{}{}
		node = node.Next
	}
	return false
}

// @leet end
