// @leet start
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func hasCycle(head *ListNode) bool {
	seen := make(map[*ListNode]struct{})
	for node := head; node != nil; node = node.Next {
		if _, exists := seen[node]; exists {
			return true
		}
		seen[node] = struct{}{}
	}
	return false
}

// @leet end
