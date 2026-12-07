/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func sumEvenGrandparent(root *TreeNode) int {
    sum := 0
    var traversal func(cur *TreeNode)
    var sumGrandchild func(cur *TreeNode) int

    traversal = func (cur *TreeNode) {
        if cur == nil {
            return
        }

        //방문
        if cur.Val % 2 == 0 {
            sum += sumGrandchild(cur)
        }
        traversal(cur.Left)
        traversal(cur.Right)
    }

    sumGrandchild = func(cur *TreeNode) int {
        s := 0
        if cur.Left != nil {
            if cur.Left.Left != nil {
                s += cur.Left.Left.Val
            }
            if cur.Left.Right != nil {
                s += cur.Left.Right.Val
            }
        }
        if cur.Right != nil {
            if cur.Right.Left != nil {
                s += cur.Right.Left.Val
            }
            if cur.Right.Right != nil {
                s += cur.Right.Right.Val
            }
        }
        return s
    }

    traversal(root)
    return sum
}