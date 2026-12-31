// @leet start
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func detectCycle(head *ListNode) *ListNode {
	collisionNode := findCollision(head)
	if collisionNode == nil {
		return nil
	}

	fromHead := head
	fromCollision := collisionNode
	for fromHead != fromCollision {
		fromHead = fromHead.Next
		fromCollision = fromCollision.Next
	}
	return fromHead
}

// fast と slow が衝突したノードを返す。
func findCollision(head *ListNode) *ListNode {
	fast := head
	slow := head
	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		slow = slow.Next
		if fast == slow {
			return fast
		}
	}
	return nil
}

// @leet end
