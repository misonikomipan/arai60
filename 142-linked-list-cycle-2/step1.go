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
	node := head
	for node != nil {
		if _, exists := seen[node]; exists {
			return node
		}
		seen[node] = struct{}{}
		node = node.Next
	}
	return nil
}

// @leet end
