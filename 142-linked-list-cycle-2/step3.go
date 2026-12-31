// @leet start
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func detectCycle(head *ListNode) *ListNode {
	seen := make(map[*ListNode]struct{})
	for node := head; node != nil; node = node.Next {
		if _, exists := seen[node]; exists {
			return node
		}
		seen[node] = struct{}{}
	}
	return nil
}

// @leet end
